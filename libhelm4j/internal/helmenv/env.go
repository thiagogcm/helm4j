// Package helmenv provisions and manages Helm CLI environments used by
// every native operation. It wraps [helm.sh/helm/v4/pkg/cli] and
// [helm.sh/helm/v4/pkg/action] into a single Env value that can be
// passed to operation-specific runners.
package helmenv

import (
	"fmt"
	"log/slog"
	"os"

	"helm.sh/helm/v4/pkg/action"
	"helm.sh/helm/v4/pkg/chart"
	"helm.sh/helm/v4/pkg/chart/loader"
	"helm.sh/helm/v4/pkg/cli"
	"helm.sh/helm/v4/pkg/downloader"
	"helm.sh/helm/v4/pkg/getter"
	"helm.sh/helm/v4/pkg/kube"

	"github.com/thiagogcm/libhelm4j/internal/helmlog"
)

// Kubernetes records which manager owns each field that Helm applies, and
// rejects changes by another manager. Helm names the manager after the running
// program by default. The name of the Helm CLI lets the library and the CLI
// upgrade each other's releases.
func init() {
	kube.ManagedFieldsManager = "helm"
}

// Env bundles the Helm CLI settings and action configuration needed by
// every Helm operation. Create one via [New].
type Env struct {
	Settings *cli.EnvSettings
	Config   *action.Configuration
}

// ClusterOpts selects where an operation works. Every operation that reads or
// changes releases embeds it in its options. Empty fields keep the choice of
// the Helm environment variables and the current kubeconfig context.
type ClusterOpts struct {
	Namespace   string `json:"namespace,omitempty"`
	KubeContext string `json:"kubeContext,omitempty"`
}

// Options configures environment initialization behavior.
type Options struct {
	ClusterOpts
}

// New provisions a fresh Helm CLI environment and action configuration.
// It mirrors the initialisation performed by the helm CLI binary so that
// every operation starts from a consistent baseline.
func New() (*Env, error) {
	return NewWithOptions(Options{})
}

// NewForCluster provisions an environment for the selected cluster.
func NewForCluster(cluster ClusterOpts) (*Env, error) {
	return NewWithOptions(Options{ClusterOpts: cluster})
}

// NewForChart provisions an environment for the selected cluster, with a
// registry client that can fetch chartRef using the settings in opts.
func NewForChart(cluster ClusterOpts, chartRef string, opts ChartPathOpts) (*Env, error) {
	env, err := NewForCluster(cluster)
	if err != nil {
		return nil, err
	}
	registryOpts, err := opts.registryOptions(chartRef)
	if err != nil {
		return nil, err
	}
	if err := env.ConnectRegistry(registryOpts); err != nil {
		return nil, err
	}
	return env, nil
}

// NewWithOptions provisions a fresh Helm CLI environment with explicit
// initialization options for shared bootstrap settings.
func NewWithOptions(opts Options) (*Env, error) {
	debugEnabled := helmlog.SetLevelFromEnv()

	settings := cli.New()
	settings.Debug = debugEnabled
	if opts.KubeContext != "" {
		settings.KubeContext = opts.KubeContext
	}
	if opts.Namespace != "" {
		settings.SetNamespace(opts.Namespace)
	}

	cfg := action.NewConfiguration(action.ConfigurationSetLogger(helmlog.Handler()))
	if err := cfg.Init(settings.RESTClientGetter(), settings.Namespace(), os.Getenv("HELM_DRIVER")); err != nil {
		return nil, fmt.Errorf("init action configuration: %w", err)
	}

	helmlog.Logger().Debug("initialized helm environment", slog.String("namespace", settings.Namespace()))

	return &Env{Settings: settings, Config: cfg}, nil
}

// LocateAndLoadChart resolves the chart reference to a path on disk and
// loads it. The locator holds the version to resolve.
func LocateAndLoadChart(chartRef string, settings *cli.EnvSettings, locator ChartLocator) (string, chart.Charter, error) {
	chartPath, err := locator.LocateChart(chartRef, settings)
	if err != nil {
		return "", nil, fmt.Errorf("locate chart: %w", err)
	}

	helmlog.Logger().Debug(
		"resolved chart reference",
		slog.String("chartRef", chartRef),
		slog.String("chartPath", chartPath),
	)

	ch, err := loader.Load(chartPath)
	if err != nil {
		return "", nil, fmt.Errorf("load chart: %w", err)
	}

	return chartPath, ch, nil
}

// ChartLocator is implemented by Helm action types that can resolve a chart
// reference to a local path (e.g. [action.Show], [action.Install]).
type ChartLocator interface {
	LocateChart(name string, settings *cli.EnvSettings) (string, error)
}

// EnsureDependencies verifies the chart's dependencies are present. When
// allowUpdate is true and dependencies are missing, it downloads them and
// reloads the chart via locator. Otherwise it returns an error pointing the
// caller to `helm dependency build`.
//
// Charts without declared dependencies pass through unchanged.
func EnsureDependencies(env *Env, ch chart.Charter, chartPath, chartRef string, allowUpdate bool, locator ChartLocator) (chart.Charter, error) {
	chAcc, err := chart.NewAccessor(ch)
	if err != nil {
		return ch, nil
	}

	deps := chAcc.MetaDependencies()
	if len(deps) == 0 {
		return ch, nil
	}

	if err := action.CheckDependencies(ch, deps); err != nil {
		if !allowUpdate {
			return nil, fmt.Errorf("missing chart dependencies: %w; run 'helm dependency build' or set dependencyUpdate", err)
		}

		helmlog.Logger().Debug("updating chart dependencies", slog.String("chartPath", chartPath))
		man := &downloader.Manager{
			ChartPath:        chartPath,
			Getters:          getter.All(env.Settings),
			RegistryClient:   env.Config.RegistryClient,
			RepositoryConfig: env.Settings.RepositoryConfig,
			RepositoryCache:  env.Settings.RepositoryCache,
			ContentCache:     env.Settings.ContentCache,
			Debug:            env.Settings.Debug,
		}
		if err := man.Update(); err != nil {
			return nil, fmt.Errorf("update dependencies: %w", err)
		}

		_, reloaded, err := LocateAndLoadChart(chartRef, env.Settings, locator)
		if err != nil {
			return nil, fmt.Errorf("reload chart after dependency update: %w", err)
		}
		return reloaded, nil
	}

	return ch, nil
}

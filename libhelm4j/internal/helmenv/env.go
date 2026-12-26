// Package helmenv provisions and manages Helm CLI environments used by
// every native operation. It wraps [helm.sh/helm/v4/pkg/cli] and
// [helm.sh/helm/v4/pkg/action] into a single Env value that can be
// passed to operation-specific runners.
package helmenv

import (
	"cmp"
	"fmt"
	"log/slog"

	"helm.sh/helm/v4/pkg/action"
	"helm.sh/helm/v4/pkg/chart"
	"helm.sh/helm/v4/pkg/chart/loader"
	"helm.sh/helm/v4/pkg/cli"
	"helm.sh/helm/v4/pkg/kube"
	"helm.sh/helm/v4/pkg/storage"
	"k8s.io/cli-runtime/pkg/genericclioptions"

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
// every Helm operation. Create one via [New], or via [NewForCluster] for an
// operation that depends on a cluster.
type Env struct {
	Settings *cli.EnvSettings
	Config   *action.Configuration
	// Namespace is the one to work in. Only [NewForCluster] sets it.
	Namespace string
}

// ClientOpts holds the settings of the client that requests an operation.
// Every operation embeds it in its options. Empty fields keep the choice of
// the environment variables.
type ClientOpts struct {
	// Cluster replaces HELM_NAMESPACE and every HELM_KUBE* variable.
	Cluster *Cluster `json:"cluster,omitempty"`
	Storage *Storage `json:"storage,omitempty"`
	Files   Files    `json:"files,omitzero"`
}

// Files holds the paths of the files that Helm shares between operations.
type Files struct {
	RepositoryConfig string `json:"repositoryConfig,omitempty"`
	RepositoryCache  string `json:"repositoryCache,omitempty"`
	RegistryConfig   string `json:"registryConfig,omitempty"`
	ContentCache     string `json:"contentCache,omitempty"`
}

// ClusterOpts selects where an operation on releases works.
type ClusterOpts struct {
	ClientOpts
	// Namespace is empty for the one of the cluster settings.
	Namespace string `json:"namespace,omitempty"`
}

// New provisions a Helm environment for an operation that needs no cluster.
func New(client ClientOpts) *Env {
	debugEnabled := helmlog.SetLevelFromEnv()

	settings := cli.New()
	settings.Debug = debugEnabled
	// Helm takes this field for the path of one file, but KUBECONFIG may list
	// several. Without it, the Kubernetes client reads the variable itself.
	settings.KubeConfig = ""
	settings.RepositoryConfig = cmp.Or(client.Files.RepositoryConfig, settings.RepositoryConfig)
	settings.RepositoryCache = cmp.Or(client.Files.RepositoryCache, settings.RepositoryCache)
	settings.RegistryConfig = cmp.Or(client.Files.RegistryConfig, settings.RegistryConfig)
	settings.ContentCache = cmp.Or(client.Files.ContentCache, settings.ContentCache)

	return &Env{
		Settings: settings,
		Config:   action.NewConfiguration(action.ConfigurationSetLogger(helmlog.Handler())),
	}
}

// NewForCluster provisions an environment for the releases of one namespace in
// the selected cluster.
func NewForCluster(opts ClusterOpts) (*Env, error) {
	return newForCluster(opts, false)
}

// NewForAllNamespaces provisions an environment for every release in the
// selected cluster.
func NewForAllNamespaces(opts ClusterOpts) (*Env, error) {
	return newForCluster(opts, true)
}

func newForCluster(opts ClusterOpts, allNamespaces bool) (*Env, error) {
	env := New(opts.ClientOpts)
	getter, err := env.selectCluster(opts)
	if err != nil {
		return nil, err
	}
	releaseNamespace := env.Namespace
	if allNamespaces {
		releaseNamespace = ""
	}
	if err := env.openReleases(getter, opts.Storage, releaseNamespace); err != nil {
		return nil, err
	}
	helmlog.Logger().Debug("initialized helm environment", slog.String("namespace", env.Namespace))
	return env, nil
}

// NewForChart provisions an environment for the selected cluster, with a
// registry client that can fetch chartRef using the settings in chart.
func NewForChart(opts ClusterOpts, chartRef string, chart ChartPathOpts) (*Env, error) {
	env, err := NewForCluster(opts)
	if err != nil {
		return nil, err
	}
	if err := env.ConnectChartRegistry(chartRef, chart); err != nil {
		return nil, err
	}
	return env, nil
}

// ClientNamespace returns the namespace of the cluster settings in client.
func ClientNamespace(client ClientOpts) (string, error) {
	env := New(client)
	if _, err := env.selectCluster(ClusterOpts{ClientOpts: client}); err != nil {
		return "", err
	}
	return env.Namespace, nil
}

// selectCluster sets the namespace of e and returns the clients for the
// selected cluster.
func (e *Env) selectCluster(opts ClusterOpts) (genericclioptions.RESTClientGetter, error) {
	if opts.Namespace != "" {
		e.Settings.SetNamespace(opts.Namespace)
	}
	getter := e.Settings.RESTClientGetter()
	if opts.Cluster == nil {
		e.Namespace = e.Settings.Namespace()
		return getter, nil
	}

	config, err := opts.Cluster.clientConfig(opts.Namespace)
	if err != nil {
		return nil, err
	}
	e.Namespace, _, err = config.Namespace()
	if err != nil {
		return nil, fmt.Errorf("read cluster settings: %w", err)
	}
	// Helm sets its request limits, retries, and user agent on every connection.
	return newClusterClients(config, getter.(*genericclioptions.ConfigFlags).WrapConfigFn), nil
}

// openReleases connects the configuration of e to the storage of the releases
// in namespace, or in every namespace if it is empty.
func (e *Env) openReleases(getter genericclioptions.RESTClientGetter, selected *Storage, namespace string) error {
	selected = cmp.Or(selected, storageFromEnv())
	helmDriver := selected.Driver
	if helmDriver == sqlDriver {
		helmDriver = "" // Helm would open a connection that nothing closes.
	}
	if err := e.Config.Init(getter, namespace, helmDriver); err != nil {
		return fmt.Errorf("init action configuration: %w", err)
	}
	if selected.Driver == sqlDriver {
		database, err := openSQL(selected.SQLConnection, namespace)
		if err != nil {
			return err
		}
		e.Config.Releases = storage.Init(database)
	}
	return nil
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

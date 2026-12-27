// Package helm connects Helm to the files, registries, and clusters that the
// settings of a client select.
package helm

import (
	"cmp"
	"context"
	"fmt"
	"log/slog"
	"strings"
	"sync"

	"helm.sh/helm/v4/pkg/action"
	"helm.sh/helm/v4/pkg/cli"
	"helm.sh/helm/v4/pkg/kube"
	"helm.sh/helm/v4/pkg/storage"
	"k8s.io/cli-runtime/pkg/genericclioptions"
	"k8s.io/client-go/rest"
)

// Kubernetes records which manager owns each field that Helm applies, and
// rejects changes by another manager. Helm names the manager after the running
// program by default. The name of the Helm CLI lets the library and the CLI
// upgrade each other's releases.
func init() {
	kube.ManagedFieldsManager = "helm"
}

// Env holds what one operation needs from Helm. An operation on releases
// connects it to a cluster with [Env.Connect] first.
type Env struct {
	Settings *cli.EnvSettings
	Config   *action.Configuration
	Log      *slog.Logger
	// Namespace is the one to work in. It is empty until the environment
	// connects or resolves it.
	Namespace string

	client ClientOptions
}

// ClientOptions holds the settings of the client that requests an operation. Empty
// fields keep the choice of the environment variables.
type ClientOptions struct {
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

// New returns an environment with the settings of client. log receives the log
// lines of Helm.
func New(client ClientOptions, log slog.Handler) *Env {
	settings := cli.New()
	// Helm takes this field for the path of one file, but KUBECONFIG may list
	// several. Without it, the Kubernetes client reads the variable itself.
	settings.KubeConfig = ""
	settings.RepositoryConfig = cmp.Or(client.Files.RepositoryConfig, settings.RepositoryConfig)
	settings.RepositoryCache = cmp.Or(client.Files.RepositoryCache, settings.RepositoryCache)
	settings.RegistryConfig = cmp.Or(client.Files.RegistryConfig, settings.RegistryConfig)
	settings.ContentCache = cmp.Or(client.Files.ContentCache, settings.ContentCache)
	// Without a limit from the environment, the Kubernetes client allows five
	// requests a second, which dominates the time to wait for many resources. The
	// API server has its own protection against too many requests.
	settings.QPS = cmp.Or(settings.QPS, -1)

	env := &Env{
		Settings: settings,
		Config:   action.NewConfiguration(action.ConfigurationSetLogger(log)),
		Log:      slog.New(log),
		client:   client,
	}
	flags := env.flags()
	tune := flags.WrapConfigFn
	warnings := &warningLog{log: env.Log}
	flags.WrapConfigFn = func(config *rest.Config) *rest.Config {
		config = tune(config)
		config.WarningHandler = warnings
		return config
	}
	return env
}

// flags returns the connection settings of Helm, which every call shares.
func (e *Env) flags() *genericclioptions.ConfigFlags {
	return e.Settings.RESTClientGetter().(*genericclioptions.ConfigFlags)
}

// Connect opens the releases of namespace in the cluster of the client. An empty
// namespace selects the one of the cluster settings. When ctx ends, so do the
// waits for the cluster.
func (e *Env) Connect(ctx context.Context, namespace string) error {
	return e.connect(ctx, namespace, false)
}

// ConnectAllNamespaces is like [Env.Connect] for the releases of every namespace.
func (e *Env) ConnectAllNamespaces(ctx context.Context) error {
	return e.connect(ctx, "", true)
}

func (e *Env) connect(ctx context.Context, namespace string, allNamespaces bool) error {
	getter, err := e.selectCluster(namespace)
	if err != nil {
		return err
	}
	releaseNamespace := e.Namespace
	if allNamespaces {
		releaseNamespace = ""
	}
	if err := e.openReleases(getter, releaseNamespace); err != nil {
		return err
	}
	// The wait options of Helm's actions would replace this deprecated field, but
	// they have no effect on the legacy wait strategy.
	e.Config.KubeClient.(*kube.Client).WaitContext = ctx
	return nil
}

// ResolveNamespace sets the namespace like [Env.Connect], without a connection to
// the cluster.
func (e *Env) ResolveNamespace(namespace string) error {
	_, err := e.selectCluster(namespace)
	return err
}

// selectCluster sets the namespace of e and returns the clients for the
// selected cluster.
func (e *Env) selectCluster(namespace string) (genericclioptions.RESTClientGetter, error) {
	if namespace != "" {
		e.Settings.SetNamespace(namespace)
	}
	if e.client.Cluster == nil {
		e.Namespace = e.Settings.Namespace()
		return e.flags(), nil
	}

	config, err := e.client.Cluster.clientConfig(namespace)
	if err != nil {
		return nil, err
	}
	e.Namespace, _, err = config.Namespace()
	if err != nil {
		return nil, fmt.Errorf("read cluster settings: %w", err)
	}
	// Helm sets its request limits, retries, and user agent on every connection.
	return newClusterClients(config, e.flags().WrapConfigFn), nil
}

// openReleases connects the configuration of e to the storage of the releases
// in namespace, or in every namespace if it is empty.
func (e *Env) openReleases(getter genericclioptions.RESTClientGetter, namespace string) error {
	selected := cmp.Or(e.client.Storage, storageFromEnv())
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
		database.SetLogger(e.Log.Handler())
		e.Config.Releases = storage.Init(database)
	}
	return nil
}

// warningLog logs each warning of the Kubernetes API server once. The Kubernetes
// client would print them to the standard error of the Java process.
type warningLog struct {
	log    *slog.Logger
	logged sync.Map
}

func (w *warningLog) HandleWarningHeader(_ int, _, text string) {
	if _, repeated := w.logged.LoadOrStore(text, true); !repeated {
		w.log.Warn(text)
	}
}

// printer turns what Helm prints into log lines. Helm writes one line at a time.
type printer struct{ log *slog.Logger }

func (p printer) Write(text []byte) (int, error) {
	p.log.Debug(strings.TrimSpace(string(text)))
	return len(text), nil
}

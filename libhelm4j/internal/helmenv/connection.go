package helmenv

import (
	"fmt"
	"sync"

	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/cli-runtime/pkg/genericclioptions"
	"k8s.io/client-go/discovery"
	"k8s.io/client-go/discovery/cached/memory"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/restmapper"
	"k8s.io/client-go/tools/clientcmd"
	clientcmdapi "k8s.io/client-go/tools/clientcmd/api"
)

// Cluster names a Kubernetes cluster and the credentials for it. Server,
// KubeconfigContent, and Kubeconfig exclude each other. Without any of them,
// Context belongs to the kubeconfig in the standard location.
type Cluster struct {
	// Kubeconfig is the path of a kubeconfig file.
	Kubeconfig        string `json:"kubeconfig,omitempty"`
	KubeconfigContent string `json:"kubeconfigContent,omitempty"`
	// Context is a context of the kubeconfig. Empty selects the current one.
	Context string `json:"context,omitempty"`

	// Server is the URL of the Kubernetes API.
	Server string `json:"server,omitempty"`
	Token  string `json:"token,omitempty"`
	// CertificateAuthority holds the PEM certificates that Server is verified
	// with. Empty selects the certificates of the system.
	CertificateAuthority string `json:"certificateAuthority,omitempty"`
}

// clientConfig returns the configuration of a client for the cluster. namespace
// replaces the one of the context, unless it is empty.
func (c *Cluster) clientConfig(namespace string) (clientcmd.ClientConfig, error) {
	config, err := c.load()
	if err != nil {
		return nil, fmt.Errorf("load kubeconfig: %w", err)
	}
	return clientcmd.NewDefaultClientConfig(*config, &clientcmd.ConfigOverrides{
		CurrentContext: c.Context,
		Context:        clientcmdapi.Context{Namespace: namespace},
	}), nil
}

func (c *Cluster) load() (*clientcmdapi.Config, error) {
	switch {
	case c.Server != "":
		return c.serverConfig(), nil
	case c.KubeconfigContent != "":
		return clientcmd.Load([]byte(c.KubeconfigContent))
	default:
		rules := clientcmd.NewDefaultClientConfigLoadingRules()
		rules.ExplicitPath = c.Kubeconfig
		return rules.Load()
	}
}

// serverConfig returns a kubeconfig with Server as its only cluster.
func (c *Cluster) serverConfig() *clientcmdapi.Config {
	const name = "helm4j"
	config := clientcmdapi.NewConfig()
	config.Clusters[name] = &clientcmdapi.Cluster{
		Server:                   c.Server,
		CertificateAuthorityData: []byte(c.CertificateAuthority),
	}
	config.AuthInfos[name] = &clientcmdapi.AuthInfo{Token: c.Token}
	config.Contexts[name] = &clientcmdapi.Context{Cluster: name, AuthInfo: name}
	config.CurrentContext = name
	return config
}

// clusterClients creates the Kubernetes clients of one operation. Unlike the
// getter of Helm's settings, it takes nothing from the environment, and it keeps
// what it discovers about the cluster in memory. The cache on disk that kubectl
// and Helm share tells clusters apart only by their URL.
type clusterClients struct {
	config clientcmd.ClientConfig
	// tune adjusts the settings of each connection.
	tune func(*rest.Config) *rest.Config
	// Helm resets the mapper after it installs custom resource definitions, so
	// every caller must get the same one.
	discovery func() (discovery.CachedDiscoveryInterface, error)
	mapper    func() (meta.RESTMapper, error)
}

var _ genericclioptions.RESTClientGetter = (*clusterClients)(nil)

func newClusterClients(config clientcmd.ClientConfig, tune func(*rest.Config) *rest.Config) *clusterClients {
	clients := &clusterClients{config: config, tune: tune}
	clients.discovery = sync.OnceValues(clients.newDiscoveryClient)
	clients.mapper = sync.OnceValues(clients.newRESTMapper)
	return clients
}

func (c *clusterClients) newDiscoveryClient() (discovery.CachedDiscoveryInterface, error) {
	config, err := c.ToRESTConfig()
	if err != nil {
		return nil, err
	}
	client, err := discovery.NewDiscoveryClientForConfig(config)
	if err != nil {
		return nil, err
	}
	return memory.NewMemCacheClient(client), nil
}

func (c *clusterClients) newRESTMapper() (meta.RESTMapper, error) {
	client, err := c.discovery()
	if err != nil {
		return nil, err
	}
	mapper := restmapper.NewDeferredDiscoveryRESTMapper(client)
	return restmapper.NewShortcutExpander(mapper, client, nil), nil
}

func (c *clusterClients) ToRESTConfig() (*rest.Config, error) {
	config, err := c.config.ClientConfig()
	if err != nil {
		return nil, err
	}
	return c.tune(config), nil
}

func (c *clusterClients) ToDiscoveryClient() (discovery.CachedDiscoveryInterface, error) {
	return c.discovery()
}

func (c *clusterClients) ToRESTMapper() (meta.RESTMapper, error) { return c.mapper() }

func (c *clusterClients) ToRawKubeConfigLoader() clientcmd.ClientConfig { return c.config }

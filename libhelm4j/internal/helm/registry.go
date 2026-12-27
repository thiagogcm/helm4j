package helm

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"

	"helm.sh/helm/v4/pkg/registry"
)

// Credentials authenticate with a repository or registry. They are empty for
// anonymous access.
type Credentials struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// TLS holds the transport settings for a repository or registry.
type TLS struct {
	CertificateFile             string `json:"certificateFile"`
	KeyFile                     string `json:"keyFile"`
	CertificateAuthorityFile    string `json:"certificateAuthorityFile"`
	InsecureSkipTLSVerification bool   `json:"insecureSkipTlsVerification"`
	PlainHTTP                   bool   `json:"plainHttp"`
}

// RegistryOptions tells how to connect to OCI registries.
type RegistryOptions struct {
	TLS         TLS
	Credentials Credentials
	// CredentialHost is the only registry that receives the credentials.
	// Every other host, including registries named by a chart's dependencies,
	// falls back to the credentials saved by `helm registry login`. An empty
	// value matches no host.
	CredentialHost string
	// PassCredentialsToAllHosts sends the credentials to every registry instead.
	PassCredentialsToAllHosts bool
	// Out receives the client's progress messages, such as a pushed digest.
	Out io.Writer
}

// ConnectRegistry builds an OCI registry client from opts and installs it in
// the action configuration, where every Helm action picks it up.
func (e *Env) ConnectRegistry(opts RegistryOptions) error {
	client, err := e.buildRegistryClient(opts)
	if err != nil {
		return fmt.Errorf("registry client: %w", err)
	}
	e.Config.RegistryClient = client
	return nil
}

// ConnectChartRegistry installs a registry client that can fetch chart. Its
// credentials reach only the host that chart names, unless it asks for more.
func (e *Env) ConnectChartRegistry(chart Chart) error {
	host, err := credentialHost(chart.Options.RepositoryURL, chart.Reference)
	if err != nil {
		return err
	}
	return e.ConnectRegistry(RegistryOptions{
		TLS:                       chart.Options.TLS,
		Credentials:               chart.Options.Credentials,
		CredentialHost:            host,
		PassCredentialsToAllHosts: chart.Options.PassCredentialsToAllHosts,
	})
}

func (e *Env) buildRegistryClient(opts RegistryOptions) (*registry.Client, error) {
	out := opts.Out
	if out == nil {
		out = io.Discard
		if e.Settings.Debug {
			out = os.Stderr
		}
	}

	clientOpts := []registry.ClientOption{
		registry.ClientOptDebug(e.Settings.Debug),
		registry.ClientOptEnableCache(true),
		registry.ClientOptWriter(out),
		registry.ClientOptCredentialsFile(e.Settings.RegistryConfig),
	}

	username, password := opts.Credentials.Username, opts.Credentials.Password
	if opts.PassCredentialsToAllHosts {
		clientOpts = append(clientOpts, registry.ClientOptBasicAuthAllHosts(username, password))
	} else {
		clientOpts = append(clientOpts, registry.ClientOptBasicAuthForHost(opts.CredentialHost, username, password))
	}

	if opts.TLS.PlainHTTP {
		clientOpts = append(clientOpts, registry.ClientOptPlainHTTP())
	}

	if opts.TLS != (TLS{PlainHTTP: opts.TLS.PlainHTTP}) {
		transport, err := opts.TLS.transport(e.Settings.Debug)
		if err != nil {
			return nil, err
		}
		clientOpts = append(clientOpts, registry.ClientOptHTTPClient(&http.Client{Transport: transport}))
	}

	return registry.NewClient(clientOpts...)
}

// credentialHost returns the registry or repository host that the caller named
// explicitly, which is the only one their credentials may reach. The
// repository URL wins over the chart reference. The result is empty when
// neither one names a host.
func credentialHost(repoURL, chartRef string) (string, error) {
	switch {
	case repoURL != "":
		parsed, err := url.Parse(repoURL)
		if err != nil {
			return "", fmt.Errorf("parse repository URL: %w", err)
		}
		return parsed.Host, nil
	case registry.IsOCI(chartRef):
		return registry.GetRegistryHost(chartRef)
	default:
		return "", nil
	}
}

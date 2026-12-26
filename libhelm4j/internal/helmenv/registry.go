package helmenv

import (
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"

	"helm.sh/helm/v4/pkg/registry"

	"github.com/thiagogcm/libhelm4j/internal/helmlog"
)

// RegistryOptions captures the authentication and transport settings used
// to build an OCI registry client. These map 1:1 to the common Helm CLI
// flags (--cert-file, --key-file, --ca-file, etc.).
type RegistryOptions struct {
	CertFile              string
	KeyFile               string
	CaFile                string
	InsecureSkipTLSVerify bool
	PlainHTTP             bool
	Username              string
	Password              string
	// CredentialHost is the only registry that receives Username and Password.
	// Every other host, including registries named by a chart's dependencies,
	// falls back to the credentials saved by `helm registry login`. An empty
	// value matches no host.
	CredentialHost string
	// PassCredentialsAll sends Username and Password to every registry instead.
	PassCredentialsAll bool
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

// ConnectChartRegistry installs a registry client that can fetch chartRef using
// the settings in chart.
func (e *Env) ConnectChartRegistry(chartRef string, chart ChartPathOpts) error {
	opts, err := chart.registryOptions(chartRef)
	if err != nil {
		return err
	}
	return e.ConnectRegistry(opts)
}

func (e *Env) buildRegistryClient(opts RegistryOptions) (*registry.Client, error) {
	out := opts.Out
	if out == nil {
		out = io.Discard
		if e.Settings.Debug {
			out = os.Stderr
		}
	}

	helmlog.Logger().Debug(
		"building registry client",
		slog.Bool("plainHTTP", opts.PlainHTTP),
		slog.Bool("insecureSkipTLSVerify", opts.InsecureSkipTLSVerify),
		slog.Bool("hasClientCert", opts.CertFile != "" || opts.KeyFile != ""),
		slog.Bool("hasCAFile", opts.CaFile != ""),
	)

	clientOpts := []registry.ClientOption{
		registry.ClientOptDebug(e.Settings.Debug),
		registry.ClientOptEnableCache(true),
		registry.ClientOptWriter(out),
		registry.ClientOptCredentialsFile(e.Settings.RegistryConfig),
	}

	if opts.PassCredentialsAll {
		clientOpts = append(clientOpts, registry.ClientOptBasicAuthAllHosts(opts.Username, opts.Password))
	} else {
		clientOpts = append(clientOpts, registry.ClientOptBasicAuthForHost(opts.CredentialHost, opts.Username, opts.Password))
	}

	if opts.PlainHTTP {
		clientOpts = append(clientOpts, registry.ClientOptPlainHTTP())
	}

	if opts.CertFile != "" || opts.KeyFile != "" || opts.CaFile != "" || opts.InsecureSkipTLSVerify {
		transport, err := newTLSTransport(e.Settings.Debug, opts)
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

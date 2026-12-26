package helmenv

import (
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"net/http"
	"os"

	"helm.sh/helm/v4/pkg/registry"
)

// buildTLSConfig creates a TLS configuration from the given registry options.
// It enforces TLS 1.2 as the minimum version.
func buildTLSConfig(opts RegistryOptions) (*tls.Config, error) {
	tlsConf := &tls.Config{ // #nosec G402
		InsecureSkipVerify: opts.InsecureSkipTLSVerify,
		MinVersion:         tls.VersionTLS12,
	}

	if opts.CertFile != "" || opts.KeyFile != "" {
		if opts.CertFile == "" || opts.KeyFile == "" {
			return nil, errors.New("both certFile and keyFile must be provided together")
		}

		cert, err := tls.LoadX509KeyPair(opts.CertFile, opts.KeyFile)
		if err != nil {
			if perr, ok := errors.AsType[*os.PathError](err); ok {
				return nil, fmt.Errorf("load client certificate (%s %q): %w", perr.Op, perr.Path, err)
			}
			return nil, fmt.Errorf("load client certificate: %w", err)
		}
		tlsConf.Certificates = []tls.Certificate{cert}
	}

	if opts.CaFile != "" {
		caData, err := os.ReadFile(opts.CaFile)
		if err != nil {
			if perr, ok := errors.AsType[*os.PathError](err); ok {
				return nil, fmt.Errorf("read CA file (%s %q): %w", perr.Op, perr.Path, err)
			}
			return nil, fmt.Errorf("read CA file: %w", err)
		}
		pool := x509.NewCertPool()
		if ok := pool.AppendCertsFromPEM(caData); !ok {
			return nil, fmt.Errorf("parse CA file: %s", opts.CaFile)
		}
		tlsConf.RootCAs = pool
	}

	return tlsConf, nil
}

// newTLSTransport returns Helm's retrying registry transport with the TLS
// settings from opts applied to the [http.Transport] at its base.
func newTLSTransport(debug bool, opts RegistryOptions) (http.RoundTripper, error) {
	tlsConfig, err := buildTLSConfig(opts)
	if err != nil {
		return nil, err
	}

	transport := registry.NewTransport(debug)
	base := transport.Base
	if logging, ok := base.(*registry.LoggingTransport); ok {
		base = logging.RoundTripper
	}
	httpTransport, ok := base.(*http.Transport)
	if !ok {
		return nil, fmt.Errorf("cannot apply TLS settings to registry transport %T", base)
	}
	httpTransport.TLSClientConfig = tlsConfig
	return transport, nil
}

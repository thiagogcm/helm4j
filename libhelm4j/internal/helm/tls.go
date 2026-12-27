package helm

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net/http"
	"os"
	"time"

	"helm.sh/helm/v4/pkg/registry"
)

// config converts the settings. It enforces TLS 1.2 as the minimum version.
func (t TLS) config() (*tls.Config, error) {
	tlsConf := &tls.Config{ // #nosec G402
		InsecureSkipVerify: t.InsecureSkipTLSVerification,
		MinVersion:         tls.VersionTLS12,
	}

	if t.CertificateFile != "" {
		cert, err := tls.LoadX509KeyPair(t.CertificateFile, t.KeyFile)
		if err != nil {
			return nil, fmt.Errorf("load client certificate: %w", err)
		}
		tlsConf.Certificates = []tls.Certificate{cert}
	}

	if t.CertificateAuthorityFile != "" {
		caData, err := os.ReadFile(t.CertificateAuthorityFile)
		if err != nil {
			return nil, fmt.Errorf("read CA file: %w", err)
		}
		pool := x509.NewCertPool()
		if ok := pool.AppendCertsFromPEM(caData); !ok {
			return nil, fmt.Errorf("parse CA file: %s", t.CertificateAuthorityFile)
		}
		tlsConf.RootCAs = pool
	}

	return tlsConf, nil
}

// transport returns Helm's retrying registry transport with the settings applied
// to the [http.Transport] at its base.
func (t TLS) transport(debug bool) (http.RoundTripper, error) {
	tlsConfig, err := t.config()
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
	httpTransport.IdleConnTimeout = time.Second // Each operation has a transport of its own.
	return transport, nil
}

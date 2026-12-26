package helmenv

import (
	"crypto/tls"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestBuildTLSConfigSetsModernDefaults(t *testing.T) {
	tlsConfig, err := buildTLSConfig(RegistryOptions{InsecureSkipTLSVerify: true})
	if err != nil {
		t.Fatalf("build TLS config: %v", err)
	}

	if tlsConfig.MinVersion != tls.VersionTLS12 {
		t.Fatalf("expected min TLS version %d, got %d", tls.VersionTLS12, tlsConfig.MinVersion)
	}
	if !tlsConfig.InsecureSkipVerify {
		t.Fatal("expected insecure skip TLS verify to be propagated")
	}
}

func TestBuildTLSConfigRequiresCertificatePair(t *testing.T) {
	tests := []RegistryOptions{
		{CertFile: "/tmp/cert.pem"},
		{KeyFile: "/tmp/key.pem"},
	}

	for _, opts := range tests {
		_, err := buildTLSConfig(opts)
		if err == nil {
			t.Fatalf("expected cert/key mismatch to fail for options: %#v", opts)
		}
	}
}

func TestNewTLSTransportAppliesConfigBehindHelmWrappers(t *testing.T) {
	for _, debug := range []bool{false, true} {
		transport, err := newTLSTransport(debug, RegistryOptions{InsecureSkipTLSVerify: true})
		if err != nil {
			t.Fatalf("debug=%t: %v", debug, err)
		}

		server := httptest.NewTLSServer(http.NotFoundHandler())
		response, err := (&http.Client{Transport: transport}).Get(server.URL)
		if err != nil {
			t.Fatalf("debug=%t: expected the self-signed certificate to be accepted: %v", debug, err)
		}
		response.Body.Close()
		server.Close()
	}
}

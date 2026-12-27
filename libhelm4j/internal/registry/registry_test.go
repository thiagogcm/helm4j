package registry

import (
	"encoding/pem"
	"errors"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/thiagogcm/libhelm4j/internal/helm"
	"github.com/thiagogcm/libhelm4j/internal/helmtest"
)

var credentials = helm.Credentials{Username: "robot", Password: "s3cret"}

// basicAuth serves the OCI API version endpoint behind basic auth.
var basicAuth = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	username, password, _ := r.BasicAuth()
	if (helm.Credentials{Username: username, Password: password}) != credentials {
		w.Header().Set("WWW-Authenticate", `Basic realm="test"`)
		w.WriteHeader(http.StatusUnauthorized)
	}
})

// newBasicAuthRegistry returns the host:port of a plain HTTP registry.
func newBasicAuthRegistry(t *testing.T) string {
	t.Helper()
	server := httptest.NewServer(basicAuth)
	t.Cleanup(server.Close)
	return strings.TrimPrefix(server.URL, "http://")
}

func useRegistryConfig(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.json")
	t.Setenv("HELM_REGISTRY_CONFIG", path)
	return path
}

func TestLoginStoresCredentialsAndLogoutRemovesThem(t *testing.T) {
	host := newBasicAuthRegistry(t)
	config := useRegistryConfig(t)

	if _, err := Login(t.Context(), helmtest.Env(), Options{Hostname: host, Credentials: credentials, TLS: helm.TLS{PlainHTTP: true}}); err != nil {
		t.Fatalf("login: %v", err)
	}
	if stored, err := os.ReadFile(config); err != nil || !strings.Contains(string(stored), host) {
		t.Fatalf("expected credentials for %s in %s, got %q (err=%v)", host, config, stored, err)
	}

	if _, err := Logout(t.Context(), helmtest.Env(), Options{Hostname: host}); err != nil {
		t.Fatalf("logout: %v", err)
	}
	if stored, err := os.ReadFile(config); err != nil || strings.Contains(string(stored), host) {
		t.Fatalf("expected credentials for %s to be gone, got %q (err=%v)", host, stored, err)
	}
}

func TestLoginTrustsCustomCA(t *testing.T) {
	server := httptest.NewTLSServer(basicAuth)
	t.Cleanup(server.Close)
	host := strings.TrimPrefix(server.URL, "https://")
	useRegistryConfig(t)
	opts := Options{Hostname: host, Credentials: credentials}

	if _, err := Login(t.Context(), helmtest.Env(), opts); err == nil {
		t.Fatal("expected the self-signed certificate to be rejected")
	}

	opts.TLS.CertificateAuthorityFile = filepath.Join(t.TempDir(), "ca.pem")
	ca := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: server.Certificate().Raw})
	if err := os.WriteFile(opts.TLS.CertificateAuthorityFile, ca, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Login(t.Context(), helmtest.Env(), opts); err != nil {
		t.Fatalf("login with custom CA: %v", err)
	}
}

func TestLoginReportsUnreadableCA(t *testing.T) {
	useRegistryConfig(t)

	opts := Options{Hostname: "localhost:1", Credentials: credentials, TLS: helm.TLS{CertificateAuthorityFile: filepath.Join(t.TempDir(), "missing.pem")}}
	if _, err := Login(t.Context(), helmtest.Env(), opts); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("expected a missing file error, got %v", err)
	}
}

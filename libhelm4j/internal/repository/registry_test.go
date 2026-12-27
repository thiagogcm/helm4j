package repository

import (
	"encoding/pem"
	"errors"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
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

func TestLoginStoresCredentialsAndLogoutRemovesThem(t *testing.T) {
	host := newBasicAuthRegistry(t)
	helmtest.UseFiles(t)
	config := helmtest.Env().Settings.RegistryConfig

	if err := Login(t.Context(), helmtest.Env(), LoginRequest{host, credentials, helm.TLS{PlainHTTP: true}}); err != nil {
		t.Fatalf("login: %v", err)
	}
	if stored, err := os.ReadFile(config); err != nil || !strings.Contains(string(stored), host) {
		t.Fatalf("expected credentials for %s in %s, got %q (err=%v)", host, config, stored, err)
	}

	if err := Logout(t.Context(), helmtest.Env(), LogoutRequest{host}); err != nil {
		t.Fatalf("logout: %v", err)
	}
	if stored, err := os.ReadFile(config); err != nil || strings.Contains(string(stored), host) {
		t.Fatalf("expected credentials for %s to be gone, got %q (err=%v)", host, stored, err)
	}
}

func TestConcurrentLoginsKeepAllCredentials(t *testing.T) {
	helmtest.UseFiles(t)
	hosts := make([]string, 10)
	var logins sync.WaitGroup
	for i := range hosts {
		hosts[i] = newBasicAuthRegistry(t)
		logins.Go(func() {
			if err := Login(t.Context(), helmtest.Env(), LoginRequest{hosts[i], credentials, helm.TLS{PlainHTTP: true}}); err != nil {
				t.Errorf("login: %v", err)
			}
		})
	}
	logins.Wait()

	stored, err := os.ReadFile(helmtest.Env().Settings.RegistryConfig)
	if err != nil {
		t.Fatal(err)
	}
	for _, host := range hosts {
		if !strings.Contains(string(stored), host) {
			t.Errorf("the credentials for %s are missing", host)
		}
	}
}

func TestLoginTrustsCustomCA(t *testing.T) {
	server := httptest.NewTLSServer(basicAuth)
	t.Cleanup(server.Close)
	host := strings.TrimPrefix(server.URL, "https://")
	helmtest.UseFiles(t)
	request := LoginRequest{Host: host, Credentials: credentials}

	if err := Login(t.Context(), helmtest.Env(), request); err == nil {
		t.Fatal("expected the self-signed certificate to be rejected")
	}

	request.Options.CertificateAuthorityFile = filepath.Join(t.TempDir(), "ca.pem")
	ca := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: server.Certificate().Raw})
	if err := os.WriteFile(request.Options.CertificateAuthorityFile, ca, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Login(t.Context(), helmtest.Env(), request); err != nil {
		t.Fatalf("login with custom CA: %v", err)
	}
}

func TestLoginReportsUnreadableCA(t *testing.T) {
	helmtest.UseFiles(t)

	request := LoginRequest{"localhost:1", credentials, helm.TLS{CertificateAuthorityFile: filepath.Join(t.TempDir(), "missing.pem")}}
	if err := Login(t.Context(), helmtest.Env(), request); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("expected a missing file error, got %v", err)
	}
}

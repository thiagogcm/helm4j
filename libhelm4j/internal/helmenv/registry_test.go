package helmenv

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

// startRegistry serves an OCI registry that asks for basic auth. It returns its
// host:port and whether it has received the username "robot".
func startRegistry(t *testing.T) (string, *atomic.Bool) {
	t.Helper()
	var authenticated atomic.Bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if username, _, _ := r.BasicAuth(); username == "robot" {
			authenticated.Store(true)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("WWW-Authenticate", `Basic realm="test"`)
		w.WriteHeader(http.StatusUnauthorized)
	}))
	t.Cleanup(server.Close)
	return strings.TrimPrefix(server.URL, "http://"), &authenticated
}

func TestConnectChartRegistryScopesCredentialsToTheNamedRegistry(t *testing.T) {
	tests := map[string]struct {
		passCredentialsAll bool
	}{
		"named registry only": {passCredentialsAll: false},
		"every registry":      {passCredentialsAll: true},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Setenv("HELM_REGISTRY_CONFIG", filepath.Join(t.TempDir(), "config.json"))
			namedHost, namedAuthenticated := startRegistry(t)
			otherHost, otherAuthenticated := startRegistry(t)

			env := New(ClientOpts{}, slog.DiscardHandler)
			err := env.ConnectChartRegistry("oci://"+namedHost+"/charts/app", ChartPathOpts{
				Username:           "robot",
				Password:           "s3cret",
				PlainHTTP:          true,
				PassCredentialsAll: tc.passCredentialsAll,
			})
			if err != nil {
				t.Fatalf("connect registry: %v", err)
			}
			for _, host := range []string{namedHost, otherHost} {
				if _, err := env.Config.RegistryClient.Tags(host + "/charts/app"); err == nil {
					t.Fatalf("expected the lookup on %s to fail", host)
				}
			}

			if !namedAuthenticated.Load() {
				t.Error("expected the named registry to receive the credentials")
			}
			if got := otherAuthenticated.Load(); got != tc.passCredentialsAll {
				t.Errorf("other registry received the credentials: %t, want %t", got, tc.passCredentialsAll)
			}
		})
	}
}

func TestCredentialHost(t *testing.T) {
	tests := []struct{ repoURL, chartRef, want string }{
		{"https://charts.example.com:8443/stable", "nginx", "charts.example.com:8443"},
		{"https://charts.example.com", "oci://registry.example.com/nginx", "charts.example.com"},
		{"", "oci://registry.example.com:5000/team/nginx", "registry.example.com:5000"},
		{"", "bitnami/nginx", ""},
		{"", "./charts/nginx", ""},
	}
	for _, tc := range tests {
		got, err := credentialHost(tc.repoURL, tc.chartRef)
		if err != nil || got != tc.want {
			t.Errorf("credentialHost(%q, %q) = %q, %v; want %q", tc.repoURL, tc.chartRef, got, err, tc.want)
		}
	}
}

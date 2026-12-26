package upgrade

import (
	"encoding/json/v2"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/thiagogcm/libhelm4j/internal/helmenv"
)

func TestInstallFallbackResolvesNamespace(t *testing.T) {
	tests := map[string]struct {
		namespace string
		want      string
	}{
		"from the current context": {"", "team-a"},
		"from the request":         {"team-b", "team-b"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			directory := t.TempDir()
			useCluster(t, directory, "team-a")
			chart := filepath.Join(directory, "app")
			writeFile(t, filepath.Join(chart, "Chart.yaml"), "apiVersion: v2\nname: app\nversion: 1.0.0\n")

			result, err := Run("demo", chart, Options{
				ClusterOpts: helmenv.ClusterOpts{Namespace: tc.namespace},
				Install:     true,
				DryRun:      "client",
				Wait:        "hookOnly",
			})
			if err != nil {
				t.Fatalf("upgrade: %v", err)
			}
			var response Response
			if err := json.Unmarshal([]byte(result), &response); err != nil {
				t.Fatalf("decode response: %v", err)
			}
			if got := response.Release.Namespace; got != tc.want {
				t.Errorf("namespace = %q, want %q", got, tc.want)
			}
		})
	}
}

// useCluster points Helm at an API server that only reports its version, which
// is all that the lookup of a missing release needs with in-memory storage.
func useCluster(t *testing.T, directory, namespace string) {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"major":"1","minor":"38","gitVersion":"v1.38.0"}`)
	}))
	t.Cleanup(server.Close)

	kubeconfig := filepath.Join(directory, "kubeconfig")
	writeFile(t, kubeconfig, fmt.Sprintf(`apiVersion: v1
kind: Config
current-context: test
contexts: [{name: test, context: {cluster: test, namespace: %s}}]
clusters: [{name: test, cluster: {server: %q}}]
`, namespace, server.URL))
	t.Setenv("KUBECONFIG", kubeconfig)
	t.Setenv("HELM_DRIVER", "memory")
	t.Setenv("HELM_NAMESPACE", "")
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("create directory for %s: %v", path, err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

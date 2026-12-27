// Package helmtest provides the Kubernetes cluster and the charts that tests of
// Helm operations need, without a real cluster.
package helmtest

import (
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"log/slog"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"

	chartv2 "helm.sh/helm/v4/pkg/chart/v2"
	"helm.sh/helm/v4/pkg/release/common"
	release "helm.sh/helm/v4/pkg/release/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/apimachinery/pkg/version"
	"k8s.io/client-go/kubernetes/scheme"

	"github.com/thiagogcm/libhelm4j/internal/helm"
)

// OtherContext is a kubeconfig context of the cluster that [UseCluster] does not
// make current.
const OtherContext = "other"

// Cluster is an API server that reports its version and stores secrets, which
// is enough for the operations on stored releases and for charts without
// resources.
type Cluster struct {
	URL string
	// Token is the only credential that the server accepts.
	Token string
	// CertificateAuthority holds the PEM certificate of the server.
	CertificateAuthority string
}

// UseCluster starts a [Cluster] and points Helm at it. namespace is the one of
// the current kubeconfig context. A second context, [OtherContext], selects the
// namespace of the same name.
func UseCluster(t *testing.T, namespace string) Cluster {
	t.Helper()
	const token = "test-token"
	server := httptest.NewTLSServer(requireToken(token, newAPI()))
	t.Cleanup(server.Close)
	cluster := Cluster{
		URL:   server.URL,
		Token: token,
		CertificateAuthority: string(pem.EncodeToMemory(&pem.Block{
			Type:  "CERTIFICATE",
			Bytes: server.Certificate().Raw,
		})),
	}

	kubeconfig := filepath.Join(t.TempDir(), "kubeconfig")
	WriteFile(t, kubeconfig, cluster.Kubeconfig(namespace))
	t.Setenv("KUBECONFIG", kubeconfig)
	t.Setenv("KUBECACHEDIR", t.TempDir())
	t.Setenv("HELM_DRIVER", "secret")
	t.Setenv("HELM_NAMESPACE", "")
	t.Setenv("HELM_KUBECONTEXT", "")
	return cluster
}

// Kubeconfig returns a kubeconfig for the cluster with the contexts that
// [UseCluster] describes.
func (c Cluster) Kubeconfig(namespace string) string {
	return fmt.Sprintf(`apiVersion: v1
kind: Config
current-context: test
contexts:
  - {name: test, context: {cluster: test, user: test, namespace: %s}}
  - {name: %[2]s, context: {cluster: test, user: test, namespace: %[2]s}}
clusters: [{name: test, cluster: {server: %[3]q, certificate-authority-data: %[4]s}}]
users: [{name: test, user: {token: %[5]s}}]
`, namespace, OtherContext, c.URL, base64.StdEncoding.EncodeToString([]byte(c.CertificateAuthority)), c.Token)
}

func requireToken(token string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+token {
			http.Error(w, "wrong token", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// Env returns an environment that takes its settings from the variables of the
// process.
func Env() *helm.Env {
	return helm.New(helm.ClientOptions{}, slog.DiscardHandler)
}

// UseFiles points Helm at an empty configuration of repositories and registries.
func UseFiles(t *testing.T) {
	t.Helper()
	directory := t.TempDir()
	t.Setenv("HELM_REPOSITORY_CONFIG", filepath.Join(directory, "repositories.yaml"))
	t.Setenv("HELM_REPOSITORY_CACHE", filepath.Join(directory, "repository"))
	t.Setenv("HELM_CONTENT_CACHE", filepath.Join(directory, "content"))
	t.Setenv("HELM_REGISTRY_CONFIG", filepath.Join(directory, "registry.json"))
}

// Release returns a revision of a release for [Store].
func Release(name string, revision int, status common.Status) *release.Release {
	return &release.Release{
		Name:    name,
		Version: revision,
		Info:    &release.Info{Status: status},
		Chart:   &chartv2.Chart{Metadata: &chartv2.Metadata{APIVersion: "v2", Name: "app", Version: "1.0.0"}},
	}
}

// Store saves releases in namespace of the current cluster.
func Store(t *testing.T, namespace string, releases ...*release.Release) {
	t.Helper()
	env := Env()
	if err := env.Connect(t.Context(), namespace); err != nil {
		t.Fatalf("connect to test cluster: %v", err)
	}
	for _, rel := range releases {
		rel.Namespace = namespace
		if err := env.Config.Releases.Create(rel); err != nil {
			t.Fatalf("store %s revision %d: %v", rel.Name, rel.Version, err)
		}
	}
}

// Chart writes the files of a chart, by relative path, and returns its
// directory. A chart without a Chart.yaml gets a minimal one.
func Chart(t *testing.T, name string, files map[string]string) string {
	t.Helper()
	directory := filepath.Join(t.TempDir(), name)
	if _, ok := files["Chart.yaml"]; !ok {
		WriteFile(t, filepath.Join(directory, "Chart.yaml"), fmt.Sprintf("apiVersion: v2\nname: %s\nversion: 1.0.0\n", name))
	}
	for path, content := range files {
		WriteFile(t, filepath.Join(directory, path), content)
	}
	return directory
}

// Dependent returns the directory of a chart named "app" that declares, but
// does not hold, a dependency named "library" from a neighboring directory.
func Dependent(t *testing.T) string {
	t.Helper()
	dependency := Chart(t, "library", nil)
	return Chart(t, "app", map[string]string{
		"Chart.yaml": fmt.Sprintf(`apiVersion: v2
name: app
version: 1.0.0
dependencies: [{name: library, version: 1.0.0, repository: "file://%s"}]
`, dependency),
	})
}

// WriteFile writes content to path and creates its directory.
func WriteFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("create directory for %s: %v", path, err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

// api is the part of the Kubernetes API that Helm's release storage uses.
type api struct {
	mu      sync.Mutex
	secrets map[string]corev1.Secret
}

func newAPI() http.Handler {
	server := &api{secrets: map[string]corev1.Secret{}}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /version", func(w http.ResponseWriter, _ *http.Request) {
		respond(w, version.Info{Major: "1", Minor: "38", GitVersion: "v1.38.0"})
	})
	mux.HandleFunc("GET /api", func(w http.ResponseWriter, _ *http.Request) {
		respond(w, metav1.APIVersions{Versions: []string{"v1"}})
	})
	mux.HandleFunc("GET /apis", func(w http.ResponseWriter, _ *http.Request) {
		respond(w, metav1.APIGroupList{})
	})
	mux.HandleFunc("GET /api/v1", func(w http.ResponseWriter, _ *http.Request) {
		respond(w, metav1.APIResourceList{GroupVersion: "v1"})
	})
	mux.HandleFunc("GET /api/v1/secrets", server.list)
	mux.HandleFunc("GET /api/v1/namespaces/{namespace}/secrets", server.list)
	mux.HandleFunc("GET /api/v1/namespaces/{namespace}/secrets/{name}", server.get)
	mux.HandleFunc("POST /api/v1/namespaces/{namespace}/secrets", server.save)
	mux.HandleFunc("PUT /api/v1/namespaces/{namespace}/secrets/{name}", server.save)
	return mux
}

// list returns secrets ordered by name, like the storage of Kubernetes.
func (a *api) list(w http.ResponseWriter, r *http.Request) {
	selector, err := labels.Parse(r.URL.Query().Get("labelSelector"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	result := corev1.SecretList{TypeMeta: metav1.TypeMeta{APIVersion: "v1", Kind: "SecretList"}}
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, key := range slices.Sorted(maps.Keys(a.secrets)) {
		secret := a.secrets[key]
		namespace := r.PathValue("namespace")
		if (namespace == "" || namespace == secret.Namespace) && selector.Matches(labels.Set(secret.Labels)) {
			result.Items = append(result.Items, secret)
		}
	}
	respond(w, result)
}

func (a *api) get(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	defer a.mu.Unlock()
	secret, ok := a.secrets[r.PathValue("namespace")+"/"+r.PathValue("name")]
	if !ok {
		http.NotFound(w, r)
		return
	}
	respond(w, secret)
}

func (a *api) save(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	secret := corev1.Secret{}
	if _, _, err := scheme.Codecs.UniversalDeserializer().Decode(body, nil, &secret); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	secret.TypeMeta = metav1.TypeMeta{APIVersion: "v1", Kind: "Secret"}
	secret.Namespace = r.PathValue("namespace")
	a.mu.Lock()
	defer a.mu.Unlock()
	a.secrets[secret.Namespace+"/"+secret.Name] = secret
	respond(w, secret)
}

func respond(w http.ResponseWriter, body any) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(body); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

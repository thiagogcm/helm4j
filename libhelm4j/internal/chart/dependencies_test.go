package chart

import (
	"encoding/base64"
	"encoding/pem"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/thiagogcm/libhelm4j/internal/helm"
	"github.com/thiagogcm/libhelm4j/internal/helmtest"
)

func TestDependenciesAreDownloaded(t *testing.T) {
	helmtest.UseFiles(t)
	chart := helmtest.Dependent(t)
	if status := inspect(t, chart).Dependencies[0].Status; status != "MISSING" {
		t.Errorf("status before the update = %s", status)
	}

	updated, err := UpdateDependencies(t.Context(), helmtest.Env(), DependencyRequest{Directory: chart})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if status := updated[0].Status; status != "PRESENT" {
		t.Errorf("status after the update = %s", status)
	}

	if err := os.RemoveAll(filepath.Join(chart, "charts")); err != nil {
		t.Fatal(err)
	}
	built, err := BuildDependencies(t.Context(), helmtest.Env(), DependencyRequest{Directory: chart})
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	if status := built[0].Status; status != "PRESENT" {
		t.Errorf("status after the build = %s", status)
	}
}

func TestDeploymentDownloadsDependenciesFromARegistry(t *testing.T) {
	helmtest.UseFiles(t)
	registry := &fakeRegistry{types: map[string]string{}, content: map[string][]byte{
		"/v2/charts/library/tags/list": []byte(`{"name": "charts/library", "tags": ["1.0.0"]}`),
	}}
	server := httptest.NewTLSServer(registry)
	t.Cleanup(server.Close)
	host := server.Listener.Addr().String()

	// The update of a deployment has no options for the registry, so the system has
	// to trust it, and its credentials are the saved ones.
	authority := filepath.Join(t.TempDir(), "ca.pem")
	helmtest.WriteFile(t, authority, string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: server.Certificate().Raw})))
	t.Setenv("SSL_CERT_FILE", authority)
	helmtest.WriteFile(t, os.Getenv("HELM_REGISTRY_CONFIG"), fmt.Sprintf(`{"auths": {%q: {"auth": %q}}}`,
		host, base64.StdEncoding.EncodeToString([]byte("robot:s3cret"))))

	if _, err := Push(t.Context(), helmtest.Env(), PushRequest{
		Archive:  archive(t, helmtest.Chart(t, "library", nil)),
		Registry: "oci://" + host + "/charts",
	}); err != nil {
		t.Fatalf("push: %v", err)
	}
	for _, version := range []string{"1.0.0", "^1.0.0"} {
		chart := helmtest.Chart(t, "app", map[string]string{"Chart.yaml": fmt.Sprintf(`apiVersion: v2
name: app
version: 1.0.0
dependencies: [{name: library, version: %s, repository: "oci://%s/charts"}]
`, version, host)})
		if _, err := template(t, chart, TemplateOptions{UpdateDependencies: true}); err != nil {
			t.Errorf("template with version %s of the dependency: %v", version, err)
		}
	}
}

func TestInspectReportsWrongVersionOfDependency(t *testing.T) {
	for version, want := range map[string]string{"1.0.0": "PRESENT", "^1.0.0": "PRESENT", "^2.0.0": "WRONG_VERSION"} {
		chart := helmtest.Chart(t, "app", map[string]string{
			"Chart.yaml": "apiVersion: v2\nname: app\nversion: 1.0.0\n" +
				"dependencies: [{name: library, version: " + version + ", repository: 'https://charts.example.com'}]\n",
			"charts/library/Chart.yaml": "apiVersion: v2\nname: library\nversion: 1.0.0\n",
		})
		if got := inspect(t, chart).Dependencies[0].Status; got != want {
			t.Errorf("status for version %s = %s, want %s", version, got, want)
		}
	}
}

func inspect(t *testing.T, chart string) *Details {
	t.Helper()
	details, err := Inspect(t.Context(), helmtest.Env(), InspectRequest{helm.Chart{Reference: chart}})
	if err != nil {
		t.Fatalf("inspect: %v", err)
	}
	return details
}

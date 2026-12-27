package repository

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/thiagogcm/libhelm4j/internal/helmtest"
)

const configured = `apiVersion: v1
repositories:
  - {name: stable, url: https://charts.helm.sh/stable}
  - {name: bitnami, url: https://charts.bitnami.com/bitnami}
`

func TestAddKeepsRepositoryWithOtherSettings(t *testing.T) {
	helmtest.UseFiles(t)
	first, second := serveIndex(t), serveIndex(t)

	steps := []struct {
		name      string
		url       string
		overwrite bool
		fails     bool
		want      string
	}{
		{"new", first, false, false, first},
		{"same settings", first, false, false, first},
		{"other settings", second, false, true, first},
		{"overwrite", second, true, false, second},
	}
	for _, step := range steps {
		err := Add(t.Context(), helmtest.Env(), AddRequest{Repository{"demo", step.url}, AddOptions{Overwrite: step.overwrite}})
		if (err != nil) != step.fails {
			t.Errorf("%s: error = %v, want an error: %t", step.name, err, step.fails)
		}
		if got, want := list(t), []Repository{{"demo", step.want}}; !slices.Equal(got, want) {
			t.Errorf("%s: repositories = %v, want %v", step.name, got, want)
		}
	}
}

func TestAddRejectsUnusableRepository(t *testing.T) {
	helmtest.UseFiles(t)
	tests := map[string]struct {
		repository Repository
		want       string
	}{
		"name with a slash": {Repository{"team/demo", serveIndex(t)}, "must not contain '/'"},
		"moved":             {Repository{"stable", "https://kubernetes-charts.storage.googleapis.com"}, "https://charts.helm.sh/stable"},
	}
	for name, tc := range tests {
		if err := Add(t.Context(), helmtest.Env(), AddRequest{Repository: tc.repository}); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: error = %v, want one with %q", name, err, tc.want)
		}
	}
}

func TestConcurrentChangesKeepEveryRepository(t *testing.T) {
	helmtest.UseFiles(t)
	helmtest.WriteFile(t, helmtest.Env().Settings.RepositoryConfig, configured)
	url := serveIndex(t)

	const count = 20
	var changes sync.WaitGroup
	for i := range count {
		changes.Go(func() {
			if err := Add(t.Context(), helmtest.Env(), AddRequest{Repository: Repository{fmt.Sprintf("demo-%d", i), url}}); err != nil {
				t.Errorf("add: %v", err)
			}
		})
		changes.Go(func() {
			if repositories, err := List(t.Context(), helmtest.Env(), ListRequest{}); err != nil || len(repositories) == 0 {
				t.Errorf("list during a change = %v, %v", repositories, err)
			}
		})
	}
	changes.Wait()

	if got, want := len(list(t)), count+2; got != want {
		t.Errorf("found %d repositories, want %d", got, want)
	}
}

func TestListRejectsInvalidConfig(t *testing.T) {
	helmtest.UseFiles(t)
	helmtest.WriteFile(t, helmtest.Env().Settings.RepositoryConfig, "repositories: [")
	if _, err := List(t.Context(), helmtest.Env(), ListRequest{}); err == nil {
		t.Fatal("expected an error for invalid YAML")
	}
}

func TestRemoveDeletesTheCachedIndex(t *testing.T) {
	helmtest.UseFiles(t)
	settings := helmtest.Env().Settings
	helmtest.WriteFile(t, settings.RepositoryConfig, configured)
	index := filepath.Join(settings.RepositoryCache, "stable-index.yaml")
	helmtest.WriteFile(t, index, "apiVersion: v1\n")

	if err := Remove(t.Context(), helmtest.Env(), RemoveRequest{[]string{"stable", "unknown"}}); err == nil {
		t.Error("expected an error for an unknown repository")
	}
	if got := len(list(t)); got != 2 {
		t.Errorf("found %d repositories after a failure, want 2", got)
	}

	if err := Remove(t.Context(), helmtest.Env(), RemoveRequest{[]string{"stable"}}); err != nil {
		t.Fatalf("remove: %v", err)
	}
	if got := list(t); len(got) != 1 || got[0].Name != "bitnami" {
		t.Errorf("repositories = %v, want only bitnami", got)
	}
	if _, err := os.Stat(index); !os.IsNotExist(err) {
		t.Errorf("expected the cached index to be gone, got %v", err)
	}
}

func TestUpdateReportsTheFailureOfEachRepository(t *testing.T) {
	helmtest.UseFiles(t)
	helmtest.WriteFile(t, helmtest.Env().Settings.RepositoryConfig, fmt.Sprintf(
		"repositories: [{name: good, url: %q}, {name: bad, url: %q}]\n", serveIndex(t), "http://127.0.0.1:1"))

	updated, err := Update(t.Context(), helmtest.Env(), UpdateRequest{})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if len(updated) != 2 || updated[0] != (Updated{Name: "good"}) || updated[1].Name != "bad" || updated[1].Failure == "" {
		t.Errorf("updated = %+v, want a failure only for bad", updated)
	}

	if _, err := Update(t.Context(), helmtest.Env(), UpdateRequest{[]string{"unknown"}}); err == nil {
		t.Error("expected an error for an unknown repository")
	}
}

func list(t *testing.T) []Repository {
	t.Helper()
	repositories, err := List(t.Context(), helmtest.Env(), ListRequest{})
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	return repositories
}

// serveIndex starts an empty chart repository and returns its URL.
func serveIndex(t *testing.T) string {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, "apiVersion: v1\nentries: {}\n")
	}))
	t.Cleanup(server.Close)
	return server.URL
}

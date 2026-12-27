package chart

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"testing"

	"github.com/thiagogcm/libhelm4j/internal/helm"
	"github.com/thiagogcm/libhelm4j/internal/helmtest"
)

func TestSearchRepositoriesNeedsRepository(t *testing.T) {
	helmtest.UseFiles(t)
	if _, err := SearchRepositories(t.Context(), helmtest.Env(), RepositorySearchRequest{}); !errors.Is(err, helm.ErrNoRepositories) {
		t.Fatalf("expected ErrNoRepositories, got %v", err)
	}
}

func TestSearchRepositoriesSelectsVersions(t *testing.T) {
	const (
		stable     = "1.0.0"
		preRelease = "1.1.0-rc.1"
	)
	helmtest.UseFiles(t)
	settings := helmtest.Env().Settings
	index := "apiVersion: v1\nentries:\n  app:\n"
	for _, version := range []string{preRelease, stable, "0.9.0"} {
		index += fmt.Sprintf("  - {apiVersion: v2, name: app, version: %s, urls: [app-%s.tgz]}\n", version, version)
	}
	helmtest.WriteFile(t, settings.RepositoryConfig, "repositories: [{name: demo, url: https://charts.example.com}]\n")
	helmtest.WriteFile(t, filepath.Join(settings.RepositoryCache, "demo-index.yaml"), index)

	tests := map[string]struct {
		options RepositorySearchOptions
		want    []string
	}{
		"latest stable":                 {RepositorySearchOptions{}, []string{stable}},
		"latest including pre-releases": {RepositorySearchOptions{IncludePreReleases: true}, []string{preRelease}},
		"all stable":                    {RepositorySearchOptions{AllVersions: true}, []string{stable, "0.9.0"}},
		"all including pre-releases":    {RepositorySearchOptions{AllVersions: true, IncludePreReleases: true}, []string{preRelease, stable, "0.9.0"}},
		"version wins over the flag":    {RepositorySearchOptions{Version: "<1.0.0", IncludePreReleases: true}, []string{"0.9.0"}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			found, err := SearchRepositories(t.Context(), helmtest.Env(), RepositorySearchRequest{"app", tc.options})
			if err != nil {
				t.Fatalf("search: %v", err)
			}
			var got []string
			for _, chart := range found {
				got = append(got, chart.Version)
			}
			if !slices.Equal(got, tc.want) {
				t.Errorf("versions = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestSearchHubReadsTheResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Path + "?" + r.URL.RawQuery; got != "/api/chartsvc/v1/charts/search?q=nginx+ingress" {
			t.Errorf("address = %s", got)
		}
		fmt.Fprint(w, `{"data": [{
			"id": "bitnami/nginx",
			"artifactHub": {"packageUrl": "https://artifacthub.io/packages/helm/bitnami/nginx"},
			"attributes": {
				"description": "Nginx chart",
				"repo": {"name": "bitnami", "url": "https://charts.bitnami.com/bitnami"}
			},
			"relationships": {"latestChartVersion": {"data": {"version": "19.0.0", "app_version": "1.27.0"}}}
		}]}`)
	}))
	t.Cleanup(server.Close)

	found, err := SearchHub(t.Context(), helmtest.Env(), HubSearchRequest{"nginx ingress", HubSearchOptions{server.URL}})
	if err != nil {
		t.Fatalf("search: %v", err)
	}
	want := []Summary{{
		"nginx", "19.0.0", "1.27.0", "Nginx chart", "bitnami", "https://charts.bitnami.com/bitnami",
		"https://artifacthub.io/packages/helm/bitnami/nginx",
	}}
	if !slices.Equal(found, want) {
		t.Errorf("found = %+v, want %+v", found, want)
	}
}

package search

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestRunMissingRepositoryConfigReturnsError(t *testing.T) {
	testHome := t.TempDir()
	repoConfig := filepath.Join(testHome, "repositories.yaml")
	repoCache := filepath.Join(testHome, "repository-cache")

	configureTestEnv(t, testHome, repoConfig, repoCache)

	_, err := Run(ModeRepo, Options{Keyword: "demo"})
	if err == nil {
		t.Fatal("expected missing repository config to return an error")
	}
	if !errors.Is(err, ErrNoRepositoriesConfigured) {
		t.Fatalf("expected no repositories configured error, got: %v", err)
	}
}

func TestRunEmptyRepositoryConfigReturnsError(t *testing.T) {
	testHome := t.TempDir()
	repoConfig := filepath.Join(testHome, "repositories.yaml")
	repoCache := filepath.Join(testHome, "repository-cache")

	if err := os.WriteFile(repoConfig, []byte("repositories: []\n"), 0o600); err != nil {
		t.Fatalf("write empty repository config: %v", err)
	}

	configureTestEnv(t, testHome, repoConfig, repoCache)

	_, err := Run(ModeRepo, Options{Keyword: "demo"})
	if err == nil {
		t.Fatal("expected empty repository config to return an error")
	}
	if !errors.Is(err, ErrNoRepositoriesConfigured) {
		t.Fatalf("expected no repositories configured error, got: %v", err)
	}
}

func TestRunInvalidRepositoryConfigReturnsError(t *testing.T) {
	testHome := t.TempDir()
	repoConfig := filepath.Join(testHome, "repositories.yaml")
	repoCache := filepath.Join(testHome, "repository-cache")

	if err := os.WriteFile(repoConfig, []byte("repositories: ["), 0o600); err != nil {
		t.Fatalf("write invalid repository config: %v", err)
	}

	configureTestEnv(t, testHome, repoConfig, repoCache)

	_, err := Run(ModeRepo, Options{Keyword: "demo"})
	if err == nil {
		t.Fatal("expected invalid repository config to return an error")
	}
	if !strings.Contains(err.Error(), "load repository config") {
		t.Fatalf("expected wrapped repository config error, got: %v", err)
	}
}

func TestRunSelectsVersions(t *testing.T) {
	const (
		stable     = "1.0.0"
		preRelease = "1.1.0-rc.1"
	)
	tests := map[string]struct {
		opts Options
		want []string
	}{
		"latest stable":                 {Options{}, []string{stable}},
		"latest including pre-releases": {Options{Devel: true}, []string{preRelease}},
		"all stable":                    {Options{Versions: true}, []string{stable, "0.9.0"}},
		"all including pre-releases":    {Options{Versions: true, Devel: true}, []string{preRelease, stable, "0.9.0"}},
		"constraint wins over the flag": {Options{Version: "<1.0.0", Devel: true}, []string{"0.9.0"}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			testHome := t.TempDir()
			repoConfig := filepath.Join(testHome, "repositories.yaml")
			repoCache := filepath.Join(testHome, "repository-cache")
			configureTestEnv(t, testHome, repoConfig, repoCache)

			index := "apiVersion: v1\nentries:\n  app:\n"
			for _, version := range []string{preRelease, stable, "0.9.0"} {
				index += fmt.Sprintf("  - {apiVersion: v2, name: app, version: %s, urls: [app-%s.tgz]}\n", version, version)
			}
			writeFile(t, repoConfig, "repositories: [{name: demo, url: https://charts.example.com}]\n")
			writeFile(t, filepath.Join(repoCache, "demo-index.yaml"), index)

			results, err := Run(ModeRepo, tc.opts)
			if err != nil {
				t.Fatalf("search: %v", err)
			}
			var got []string
			for _, result := range results {
				got = append(got, result.Version)
			}
			if !slices.Equal(got, tc.want) {
				t.Errorf("versions = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestParseModeRejectsUnknownValue(t *testing.T) {
	_, err := ParseMode("something-else")
	if err == nil {
		t.Fatal("expected unsupported mode to return an error")
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func configureTestEnv(t *testing.T, testHome, repoConfig, repoCache string) {
	t.Helper()

	t.Setenv("HELM_CONFIG_HOME", filepath.Join(testHome, "config"))
	t.Setenv("HELM_CACHE_HOME", filepath.Join(testHome, "cache"))
	t.Setenv("HELM_DATA_HOME", filepath.Join(testHome, "data"))
	t.Setenv("HELM_REPOSITORY_CONFIG", repoConfig)
	t.Setenv("HELM_REPOSITORY_CACHE", repoCache)
	t.Setenv("HELM_REGISTRY_CONFIG", filepath.Join(testHome, "registry", "config.json"))
	t.Setenv("HELM_DEBUG", "false")

	if err := os.MkdirAll(repoCache, 0o755); err != nil {
		t.Fatalf("create repository cache dir: %v", err)
	}
}

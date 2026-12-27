package chart

import (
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

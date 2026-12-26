package pkg

import (
	"encoding/json/v2"
	"os"
	"path/filepath"
	"testing"

	"github.com/thiagogcm/libhelm4j/internal/helmtest"
)

func TestRunUpdatesDependencies(t *testing.T) {
	chart := helmtest.Dependent(t)
	destination := t.TempDir()

	if _, err := Run(chart, Options{Destination: destination}); err == nil {
		t.Fatal("expected an error for the missing dependency")
	}
	if _, err := Run(chart, Options{Destination: destination, DependencyUpdate: true}); err != nil {
		t.Fatalf("package: %v", err)
	}
	if _, err := os.Stat(filepath.Join(chart, "charts", "library-1.0.0.tgz")); err != nil {
		t.Errorf("expected the dependency in the chart: %v", err)
	}
}

func TestRunReturnsAbsolutePath(t *testing.T) {
	directory := t.TempDir()
	t.Chdir(directory)

	result, err := Run(helmtest.Chart(t, "app", nil), Options{})
	if err != nil {
		t.Fatalf("package: %v", err)
	}
	var response Response
	if err := json.Unmarshal([]byte(result), &response); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if want := filepath.Join(directory, "app-1.0.0.tgz"); response.Path != want {
		t.Errorf("path = %q, want %q", response.Path, want)
	}
}

func TestRunRequiresKeyToSign(t *testing.T) {
	destination := t.TempDir()

	if _, err := Run(helmtest.Chart(t, "app", nil), Options{Destination: destination, Sign: true}); err == nil {
		t.Fatal("expected an error without a key")
	}
	if entries, _ := os.ReadDir(destination); len(entries) != 0 {
		t.Errorf("expected no unsigned package, got %v", entries)
	}
}

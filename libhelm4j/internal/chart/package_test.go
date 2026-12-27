package chart

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/thiagogcm/libhelm4j/internal/helmtest"
)

func TestPackageUpdatesDependencies(t *testing.T) {
	chart := helmtest.Dependent(t)
	options := PackageOptions{Destination: t.TempDir()}
	if _, err := Package(t.Context(), helmtest.Env(), PackageRequest{chart, options}); err == nil {
		t.Fatal("expected an error for the missing dependency")
	}
	options.UpdateDependencies = true
	if _, err := Package(t.Context(), helmtest.Env(), PackageRequest{chart, options}); err != nil {
		t.Fatalf("package: %v", err)
	}
	if _, err := os.Stat(filepath.Join(chart, "charts", "library-1.0.0.tgz")); err != nil {
		t.Errorf("expected the dependency in the chart: %v", err)
	}
}

func TestPackageIsReproducible(t *testing.T) {
	t.Setenv("SOURCE_DATE_EPOCH", "1700000000")
	var archives [2][]byte
	for i := range archives {
		chart := helmtest.Chart(t, "app", nil)
		modified := time.Now().Add(time.Duration(-i) * time.Hour)
		if err := os.Chtimes(filepath.Join(chart, "Chart.yaml"), modified, modified); err != nil {
			t.Fatal(err)
		}
		var err error
		if archives[i], err = os.ReadFile(archive(t, chart)); err != nil {
			t.Fatal(err)
		}
	}
	if !bytes.Equal(archives[0], archives[1]) {
		t.Error("expected equal archives for files with different times")
	}
}

func TestPackageReturnsAbsolutePath(t *testing.T) {
	directory := t.TempDir()
	t.Chdir(directory)
	path, err := Package(t.Context(), helmtest.Env(), PackageRequest{Directory: helmtest.Chart(t, "app", nil)})
	if err != nil {
		t.Fatalf("package: %v", err)
	}
	if want := filepath.Join(directory, "app-1.0.0.tgz"); path != want {
		t.Errorf("path = %q, want %q", path, want)
	}
}

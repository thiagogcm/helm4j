package uninstall

import (
	"strings"
	"testing"

	"github.com/thiagogcm/libhelm4j/internal/helmtest"
)

func TestRunReportsNoReleaseWhenNoneExists(t *testing.T) {
	helmtest.UseCluster(t, "default")

	result, err := Run("missing", Options{IgnoreNotFound: true, Wait: "hookOnly"})
	if err != nil {
		t.Fatalf("uninstall: %v", err)
	}
	if want := `{"info":""}`; result != want {
		t.Errorf("response = %s, want %s", result, want)
	}
}

func TestRunRejectsUnknownDeletionPropagation(t *testing.T) {
	_, err := Run("demo", Options{DeletionPropagation: "Foreground"})
	if err == nil || !strings.Contains(err.Error(), `"Foreground"`) {
		t.Fatalf("expected an error naming the unknown value, got %v", err)
	}
}

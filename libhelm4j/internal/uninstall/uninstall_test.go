package uninstall

import (
	"strings"
	"testing"

	"github.com/thiagogcm/libhelm4j/internal/helmtest"
)

func TestRunReportsNoReleaseWhenNoneExists(t *testing.T) {
	helmtest.UseCluster(t, "default")

	response, err := Run(t.Context(), helmtest.Env(), Options{Name: "missing", IgnoreNotFound: true, Wait: "hookOnly"})
	if err != nil {
		t.Fatalf("uninstall: %v", err)
	}
	if response.Release != nil {
		t.Errorf("release = %v, want none", response.Release)
	}
}

func TestRunRejectsUnknownDeletionPropagation(t *testing.T) {
	_, err := Run(t.Context(), helmtest.Env(), Options{Name: "demo", DeletionPropagation: "Foreground"})
	if err == nil || !strings.Contains(err.Error(), `"Foreground"`) {
		t.Fatalf("expected an error naming the unknown value, got %v", err)
	}
}

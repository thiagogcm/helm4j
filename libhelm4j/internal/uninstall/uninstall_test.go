package uninstall

import (
	"encoding/json/v2"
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
	var response Response
	if err := json.Unmarshal([]byte(result), &response); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if response.Release != nil {
		t.Errorf("release = %v, want none", response.Release)
	}
}

func TestRunRejectsUnknownDeletionPropagation(t *testing.T) {
	_, err := Run("demo", Options{DeletionPropagation: "Foreground"})
	if err == nil || !strings.Contains(err.Error(), `"Foreground"`) {
		t.Fatalf("expected an error naming the unknown value, got %v", err)
	}
}

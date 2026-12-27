package chart

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"

	"github.com/thiagogcm/libhelm4j/internal/helm"
	"github.com/thiagogcm/libhelm4j/internal/helmtest"
)

const hook = `apiVersion: v1
kind: ConfigMap
metadata:
  name: hook
  annotations: {"helm.sh/hook": pre-install}
`

func TestTemplateReturnsHooksApartFromTheManifest(t *testing.T) {
	rendered, err := template(t, helmtest.Chart(t, "app", map[string]string{"templates/hook.yaml": hook}), TemplateOptions{})
	if err != nil {
		t.Fatalf("template: %v", err)
	}
	if len(rendered.Hooks) != 1 || rendered.Hooks[0].Path != "app/templates/hook.yaml" || rendered.Manifest != "" {
		t.Errorf("hooks = %v, manifest = %q, want only a hook", rendered.Hooks, rendered.Manifest)
	}
}

func TestTemplateRejectsIncompleteChart(t *testing.T) {
	chart := helmtest.Dependent(t)
	if _, err := template(t, chart, TemplateOptions{}); err == nil || !strings.Contains(err.Error(), "library") {
		t.Fatalf("expected an error naming the missing dependency, got %v", err)
	}
	if _, err := template(t, chart, TemplateOptions{UpdateDependencies: true}); err != nil {
		t.Errorf("with updateDependencies: %v", err)
	}
}

func TestTemplateRejectsLibraryChart(t *testing.T) {
	chart := helmtest.Chart(t, "library", map[string]string{
		"Chart.yaml": "apiVersion: v2\nname: library\nversion: 1.0.0\ntype: library\n",
	})
	if _, err := template(t, chart, TemplateOptions{}); err == nil || !strings.Contains(err.Error(), "not installable") {
		t.Fatalf("expected an error for a library chart, got %v", err)
	}
}

func TestTemplateNeedsNoStorageOfReleases(t *testing.T) {
	storage := &helm.Storage{Driver: "sql", SQLConnection: "postgres://127.0.0.1:1/helm"}
	env := helm.New(helm.ClientOptions{Storage: storage}, slog.DiscardHandler)
	request := TemplateRequest{Name: "demo", Chart: helm.Chart{Reference: helmtest.Chart(t, "app", nil)}}
	if _, err := Template(t.Context(), env, request); err != nil {
		t.Fatalf("template: %v", err)
	}
}

func TestTemplateWarnsAboutDeprecatedChart(t *testing.T) {
	chart := helmtest.Chart(t, "app", map[string]string{
		"Chart.yaml": "apiVersion: v2\nname: app\nversion: 1.0.0\ndeprecated: true\n",
	})
	var log bytes.Buffer
	env := helm.New(helm.ClientOptions{}, slog.NewTextHandler(&log, nil))
	if _, err := Template(t.Context(), env, TemplateRequest{Name: "demo", Chart: helm.Chart{Reference: chart}}); err != nil {
		t.Fatalf("template: %v", err)
	}
	if !strings.Contains(log.String(), "deprecated") {
		t.Errorf("log = %q, want a warning", &log)
	}
}

func template(t *testing.T, chart string, options TemplateOptions) (*Rendered, error) {
	t.Helper()
	return Template(t.Context(), helmtest.Env(), TemplateRequest{"demo", helm.Chart{Reference: chart}, options})
}

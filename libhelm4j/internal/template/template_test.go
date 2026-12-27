package template

import (
	"regexp"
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

func TestRunRendersHooksUnlessDisabled(t *testing.T) {
	chart := helmtest.Chart(t, "app", map[string]string{"templates/hook.yaml": hook})
	for _, disabled := range []bool{false, true} {
		response := render(t, "demo", chart, Options{DisableHooks: disabled})
		if got := strings.Contains(response.Manifest, "# Source: app/templates/hook.yaml"); got == disabled {
			t.Errorf("with disableHooks=%t, manifest contains hook = %t", disabled, got)
		}
	}
}

func TestRunResolvesReleaseName(t *testing.T) {
	chart := helmtest.Chart(t, "app", nil)
	tests := map[string]struct {
		name string
		opts Options
		want string
	}{
		"given":     {"demo", Options{}, `^demo$`},
		"generated": {"", Options{GenerateName: true}, `^app-\d+$`},
		"template":  {"", Options{NameTemplate: `{{ "DEMO" | lower }}`}, `^demo$`},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			got := render(t, tc.name, chart, tc.opts).Release.Name
			if !regexp.MustCompile(tc.want).MatchString(got) {
				t.Errorf("release name = %q, want a match for %s", got, tc.want)
			}
		})
	}

	if _, err := Run(t.Context(), helmtest.Env(), Options{Chart: helm.Chart{Reference: chart}}); err == nil {
		t.Error("expected an error without a release name")
	}
}

func TestRunRejectsIncompleteChart(t *testing.T) {
	chart := helmtest.Dependent(t)

	if _, err := Run(t.Context(), helmtest.Env(), Options{Name: "demo", Chart: helm.Chart{Reference: chart}}); err == nil || !strings.Contains(err.Error(), "library") {
		t.Fatalf("expected an error naming the missing dependency, got %v", err)
	}
	render(t, "demo", chart, Options{DependencyUpdate: true})
}

func TestRunRejectsLibraryChart(t *testing.T) {
	chart := helmtest.Chart(t, "library", map[string]string{
		"Chart.yaml": "apiVersion: v2\nname: library\nversion: 1.0.0\ntype: library\n",
	})

	if _, err := Run(t.Context(), helmtest.Env(), Options{Name: "demo", Chart: helm.Chart{Reference: chart}}); err == nil || !strings.Contains(err.Error(), "not installable") {
		t.Fatalf("expected an error for a library chart, got %v", err)
	}
}

func render(t *testing.T, releaseName, chart string, opts Options) Response {
	t.Helper()
	opts.Name, opts.Chart.Reference = releaseName, chart
	response, err := Run(t.Context(), helmtest.Env(), opts)
	if err != nil {
		t.Fatalf("template: %v", err)
	}
	return response
}

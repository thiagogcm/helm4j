package chart

import (
	"path/filepath"
	"testing"

	"github.com/thiagogcm/libhelm4j/internal/helmtest"
)

func TestLint(t *testing.T) {
	const (
		unnamed = "apiVersion: v2\nversion: 1.0.0\n"
		named   = "apiVersion: v2\nname: app\nversion: 1.0.0\n"
	)
	broken := helmtest.Chart(t, "broken", map[string]string{"Chart.yaml": unnamed})
	noTemplates := helmtest.Chart(t, "app", map[string]string{"Chart.yaml": named})
	parent := helmtest.Chart(t, "app", map[string]string{
		"Chart.yaml":               named,
		"templates/NOTES.txt":      "Installed.\n",
		"charts/broken/Chart.yaml": unnamed,
	})
	archived := archive(t, helmtest.Chart(t, "app", map[string]string{
		"Chart.yaml":                named + "dependencies: [{name: library, version: 1.0.0}]\n",
		"templates/NOTES.txt":       "Installed.\n",
		"charts/library/Chart.yaml": "apiVersion: v2\nname: library\nversion: 1.0.0\n",
	}))
	tests := map[string]struct {
		path     string
		options  LintOptions
		passed   bool
		severity string
		file     string
	}{
		"error":              {broken, LintOptions{}, false, "ERROR", "Chart.yaml"},
		"warning":            {noTemplates, LintOptions{}, true, "WARNING", "templates"},
		"warning for strict": {noTemplates, LintOptions{Strict: true}, false, "WARNING", "templates"},
		"subchart":           {parent, LintOptions{WithSubcharts: true}, false, "ERROR", "charts/broken/Chart.yaml"},
		"archive":            {archived, LintOptions{WithSubcharts: true}, true, "WARNING", "charts/library/templates"},
		"not a chart":        {filepath.Join(t.TempDir(), "missing"), LintOptions{}, false, "ERROR", ""},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			report, err := Lint(t.Context(), helmtest.Env(), LintRequest{tc.path, tc.options})
			if err != nil {
				t.Fatalf("lint: %v", err)
			}
			if report.Passed != tc.passed {
				t.Errorf("passed = %t, want %t", report.Passed, tc.passed)
			}
			for _, message := range report.Messages {
				if message.Severity == tc.severity && filepath.Clean(message.Path) == filepath.Clean(tc.file) {
					return
				}
			}
			t.Errorf("expected a message with severity %s for %q, got %v", tc.severity, tc.file, report.Messages)
		})
	}
}

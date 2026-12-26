package lint

import (
	"encoding/json/v2"
	"path/filepath"
	"testing"

	"github.com/thiagogcm/libhelm4j/internal/helmtest"
)

const (
	unnamed = "apiVersion: v2\nversion: 1.0.0\n"
	named   = "apiVersion: v2\nname: app\nversion: 1.0.0\n"
)

func TestRunCountsCharts(t *testing.T) {
	broken := helmtest.Chart(t, "broken", map[string]string{"Chart.yaml": unnamed})
	parent := helmtest.Chart(t, "app", map[string]string{
		"Chart.yaml":               named,
		"charts/broken/Chart.yaml": unnamed,
	})
	tests := map[string]struct {
		path                  string
		opts                  Options
		total, tested, failed int
	}{
		"several errors in one chart": {broken, Options{}, 1, 1, 1},
		"with subcharts":              {parent, Options{WithSubcharts: true}, 2, 2, 2},
		"not a chart":                 {filepath.Join(t.TempDir(), "missing"), Options{}, 1, 0, 1},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			response := lint(t, tc.path, tc.opts)
			if response.TotalCharts != tc.total || response.ChartsTested != tc.tested || response.ChartsFailed != tc.failed {
				t.Errorf("total, tested, failed = %d, %d, %d, want %d, %d, %d",
					response.TotalCharts, response.ChartsTested, response.ChartsFailed, tc.total, tc.tested, tc.failed)
			}
			if !hasSeverity(response, "ERROR") {
				t.Errorf("expected an error message, got %v", response.Messages)
			}
		})
	}
}

func TestRunOmitsInformationWhenQuiet(t *testing.T) {
	chart := helmtest.Chart(t, "app", map[string]string{"templates/NOTES.txt": "Installed.\n"})

	if response := lint(t, chart, Options{}); !hasSeverity(response, "INFO") {
		t.Fatalf("expected the chart to cause an information message, got %v", response.Messages)
	}
	if response := lint(t, chart, Options{Quiet: true}); len(response.Messages) != 0 {
		t.Errorf("messages = %v, want none", response.Messages)
	}
}

func hasSeverity(response Response, severity string) bool {
	for _, message := range response.Messages {
		if message.Severity == severity {
			return true
		}
	}
	return false
}

func lint(t *testing.T, path string, opts Options) Response {
	t.Helper()
	result, err := Run(path, opts)
	if err != nil {
		t.Fatalf("lint: %v", err)
	}
	var response Response
	if err := json.Unmarshal([]byte(result), &response); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	return response
}

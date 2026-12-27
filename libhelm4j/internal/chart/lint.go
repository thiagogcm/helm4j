package chart

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"

	"helm.sh/helm/v4/pkg/action"
	"helm.sh/helm/v4/pkg/chart/v2/lint/support"

	"github.com/thiagogcm/libhelm4j/internal/helm"
)

// LintOptions holds the options of [Lint].
type LintOptions struct {
	Values helm.Values `json:"values"`
	// Strict makes a chart with warnings fail.
	Strict        bool `json:"strict"`
	WithSubcharts bool `json:"withSubcharts"`
}

// LintRequest names the directory or the archive of a chart for [Lint].
type LintRequest struct {
	Path    string      `json:"path"`
	Options LintOptions `json:"options"`
}

// LintReport holds the findings of [Lint].
type LintReport struct {
	Passed   bool          `json:"passed"`
	Messages []LintMessage `json:"messages"`
}

// LintMessage is a finding.
type LintMessage struct {
	// Severity is the name of a Java enum constant.
	Severity string `json:"severity"`
	// Path is relative to the chart. It is empty for the chart as a whole.
	Path    string `json:"path"`
	Message string `json:"message"`
}

// Lint checks a chart for mistakes. They are a result, not an error.
func Lint(_ context.Context, env *helm.Env, request LintRequest) (*LintReport, error) {
	if err := env.ResolveNamespace(); err != nil {
		return nil, err
	}
	values, err := request.Options.Values.Merge()
	if err != nil {
		return nil, err
	}
	charts := []string{""}
	if request.Options.WithSubcharts {
		subcharts, err := findSubcharts(request.Path)
		if err != nil {
			return nil, fmt.Errorf("find subcharts: %w", err)
		}
		charts = append(charts, subcharts...)
	}

	client := action.NewLint()
	client.Strict = request.Options.Strict
	client.Namespace = env.Namespace
	report := &LintReport{Passed: true}
	for _, chart := range charts {
		result := client.Run([]string{filepath.Join(request.Path, chart)}, values)
		report.Passed = report.Passed && len(result.Errors) == 0
		for _, message := range result.Messages {
			path := message.Path
			if filepath.IsAbs(path) { // The chart itself, or a temporary copy of an archive.
				path = ""
			}
			report.Messages = append(report.Messages,
				LintMessage{severity(message.Severity), filepath.Join(chart, path), message.Err.Error()})
		}
		// The errors of a chart that Helm could check are among its messages. A
		// chart that Helm could not read has only errors.
		if len(result.Messages) == 0 {
			for _, err := range result.Errors {
				report.Messages = append(report.Messages, LintMessage{severity(support.ErrorSev), chart, err.Error()})
			}
		}
	}
	return report, nil
}

// findSubcharts returns the charts below the charts/ directory of a chart, both
// unpacked and archived, relative to the chart.
func findSubcharts(chart string) ([]string, error) {
	var subcharts []string
	err := filepath.WalkDir(filepath.Join(chart, "charts"), func(path string, entry fs.DirEntry, err error) error {
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		if err != nil {
			return err
		}
		if entry.Name() == "Chart.yaml" {
			path = filepath.Dir(path)
		} else if !strings.HasSuffix(path, ".tgz") && !strings.HasSuffix(path, ".tar.gz") {
			return nil
		}
		subchart, err := filepath.Rel(chart, path)
		subcharts = append(subcharts, subchart)
		return err
	})
	return subcharts, err
}

func severity(value int) string {
	switch value {
	case support.ErrorSev:
		return "ERROR"
	case support.WarningSev:
		return "WARNING"
	default:
		return "INFO"
	}
}

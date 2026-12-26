// Package lint implements `helm lint` — static analysis of Helm charts
// for best practices and potential issues.
package lint

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"

	"helm.sh/helm/v4/pkg/action"
	"helm.sh/helm/v4/pkg/chart/v2/lint/support"

	"github.com/thiagogcm/libhelm4j/internal/helmenv"
)

// Options captures the Helm flags relevant to `helm lint`.
type Options struct {
	Path string `json:"path"`

	Strict        bool           `json:"strict,omitempty"`
	Quiet         bool           `json:"quiet,omitempty"`
	WithSubcharts bool           `json:"withSubcharts,omitempty"`
	Values        map[string]any `json:"values,omitempty"`
}

// Message represents a single lint finding.
type Message struct {
	Severity string `json:"severity"`
	Message  string `json:"message"`
}

// Response holds the findings and how many charts were checked.
type Response struct {
	Messages     []Message `json:"messages"`
	TotalCharts  int       `json:"totalCharts"`
	ChartsTested int       `json:"chartsTested"`
	ChartsFailed int       `json:"chartsFailed"`
}

// Run checks a chart.
func Run(_ context.Context, env *helmenv.Env, opts Options) (Response, error) {
	if err := env.ResolveNamespace(); err != nil {
		return Response{}, err
	}

	client := action.NewLint()
	client.Strict = opts.Strict
	client.Namespace = env.Namespace

	vals := opts.Values
	if vals == nil {
		vals = make(map[string]any)
	}

	paths := []string{opts.Path}
	if opts.WithSubcharts {
		subcharts, err := findSubcharts(opts.Path)
		if err != nil {
			return Response{}, fmt.Errorf("find subcharts: %w", err)
		}
		paths = append(paths, subcharts...)
	}

	resp := Response{TotalCharts: len(paths)}
	for _, path := range paths {
		result := client.Run([]string{path}, vals)
		resp.ChartsTested += result.TotalChartsLinted
		if len(result.Errors) > 0 {
			resp.ChartsFailed++
		}
		for _, msg := range result.Messages {
			if opts.Quiet && msg.Severity <= support.InfoSev {
				continue
			}
			resp.Messages = append(resp.Messages, Message{
				Severity: mapSeverity(msg.Severity),
				Message:  msg.Err.Error(),
			})
		}
		// The errors of a chart that Helm could lint are among its messages. A
		// chart that Helm could not read has only errors.
		if len(result.Messages) == 0 {
			for _, err := range result.Errors {
				resp.Messages = append(resp.Messages, Message{
					Severity: mapSeverity(support.ErrorSev),
					Message:  err.Error(),
				})
			}
		}
	}

	return resp, nil
}

// findSubcharts returns the paths of the charts below the charts/ directory of
// chartPath, both unpacked and archived.
func findSubcharts(chartPath string) ([]string, error) {
	var subcharts []string
	err := filepath.WalkDir(filepath.Join(chartPath, "charts"), func(path string, entry fs.DirEntry, err error) error {
		switch {
		case errors.Is(err, fs.ErrNotExist):
			return nil
		case err != nil:
			return err
		case entry.Name() == "Chart.yaml":
			subcharts = append(subcharts, filepath.Dir(path))
		case strings.HasSuffix(path, ".tgz"), strings.HasSuffix(path, ".tar.gz"):
			subcharts = append(subcharts, path)
		}
		return nil
	})
	return subcharts, err
}

func mapSeverity(severity int) string {
	switch severity {
	case support.InfoSev:
		return "INFO"
	case support.WarningSev:
		return "WARNING"
	case support.ErrorSev:
		return "ERROR"
	default:
		return "UNKNOWN"
	}
}

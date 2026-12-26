// Package lint implements `helm lint` — static analysis of Helm charts
// for best practices and potential issues.
package lint

import (
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"path/filepath"
	"strings"

	"helm.sh/helm/v4/pkg/action"
	"helm.sh/helm/v4/pkg/chart/v2/lint/support"

	"github.com/thiagogcm/libhelm4j/internal/bridge"
	"github.com/thiagogcm/libhelm4j/internal/helmenv"
	"github.com/thiagogcm/libhelm4j/internal/helmlog"
)

// Options captures the Helm flags relevant to `helm lint`.
type Options struct {
	helmenv.ClientOpts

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

// Response is the top-level JSON payload returned across the FFM boundary.
type Response struct {
	Messages     []Message `json:"messages"`
	TotalCharts  int       `json:"totalCharts"`
	ChartsTested int       `json:"chartsTested"`
	ChartsFailed int       `json:"chartsFailed"`
}

// Run executes a helm lint operation for the given chart path.
// It returns the JSON-encoded response string or an error.
func Run(chartPath string, opts Options) (string, error) {
	log := helmlog.Logger().With(
		slog.String("operation", "lint"),
		slog.String("chartPath", chartPath),
	)

	if strings.TrimSpace(chartPath) == "" {
		return "", fmt.Errorf("chart path is required")
	}

	log.Debug("running helm lint")

	namespace, err := helmenv.ClientNamespace(opts.ClientOpts)
	if err != nil {
		return "", fmt.Errorf("bootstrap helm: %w", err)
	}

	client := action.NewLint()
	client.Strict = opts.Strict
	client.Namespace = namespace

	vals := opts.Values
	if vals == nil {
		vals = make(map[string]any)
	}

	paths := []string{chartPath}
	if opts.WithSubcharts {
		subcharts, err := findSubcharts(chartPath)
		if err != nil {
			return "", fmt.Errorf("find subcharts: %w", err)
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

	out, err := bridge.MarshalJSON(resp)
	if err != nil {
		return "", err
	}

	log.Debug("helm lint completed", slog.Int("messages", len(resp.Messages)))
	return out, nil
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

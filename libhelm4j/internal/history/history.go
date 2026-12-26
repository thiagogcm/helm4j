// Package history implements `helm history` — viewing the revision history
// of a release.
package history

import (
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/thiagogcm/libhelm4j/internal/bridge"
	"github.com/thiagogcm/libhelm4j/internal/helmenv"
	"github.com/thiagogcm/libhelm4j/internal/helmlog"
	"github.com/thiagogcm/libhelm4j/internal/releaseutil"
)

// Options captures the Helm flags relevant to `helm history`.
type Options struct {
	helmenv.ClusterOpts

	// Max limits the result to the latest revisions. Zero returns all of them.
	Max int `json:"max,omitempty"`
}

// Entry represents one revision in the release history.
type Entry struct {
	Revision     int    `json:"revision"`
	Updated      string `json:"updated"`
	Status       string `json:"status"`
	Chart        string `json:"chart"`
	ChartVersion string `json:"chartVersion"`
	AppVersion   string `json:"appVersion"`
	Description  string `json:"description"`
}

// Response is the top-level JSON payload returned across the FFM boundary.
type Response struct {
	Entries []Entry `json:"entries"`
}

// Run executes a helm history operation for the given release name.
func Run(releaseName string, opts Options) (string, error) {
	log := helmlog.Logger().With(
		slog.String("operation", "history"),
		slog.String("releaseName", releaseName),
	)

	if strings.TrimSpace(releaseName) == "" {
		return "", errors.New("release name is required")
	}

	log.Debug("running helm history")

	env, err := helmenv.NewForCluster(opts.ClusterOpts)
	if err != nil {
		return "", fmt.Errorf("bootstrap helm: %w", err)
	}

	revisions, err := releaseutil.History(env.Config, releaseName)
	if err != nil {
		return "", fmt.Errorf("helm history: %w", err)
	}
	if opts.Max > 0 && len(revisions) > opts.Max {
		revisions = revisions[len(revisions)-opts.Max:]
	}

	entries := make([]Entry, 0, len(revisions))
	for _, info := range revisions {
		entries = append(entries, Entry{
			Revision:     info.Revision,
			Updated:      info.LastDeployed,
			Status:       info.Status,
			Chart:        info.ChartName,
			ChartVersion: info.ChartVersion,
			AppVersion:   info.AppVersion,
			Description:  info.Description,
		})
	}

	resp := Response{Entries: entries}
	result, err := bridge.MarshalJSON(resp)
	if err != nil {
		return "", err
	}

	log.Debug("helm history completed", slog.Int("entries", len(entries)))
	return result, nil
}

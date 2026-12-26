// Package history implements `helm history` — viewing the revision history
// of a release.
package history

import (
	"context"

	"github.com/thiagogcm/libhelm4j/internal/helmenv"
	"github.com/thiagogcm/libhelm4j/internal/releaseutil"
)

// Options captures the Helm flags relevant to `helm history`.
type Options struct {
	Name      string `json:"name"`
	Namespace string `json:"namespace,omitempty"`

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

// Response lists revisions, oldest first.
type Response struct {
	Entries []Entry `json:"entries"`
}

// Run returns the revisions of a release.
func Run(ctx context.Context, env *helmenv.Env, opts Options) (Response, error) {
	if err := env.Connect(ctx, opts.Namespace); err != nil {
		return Response{}, err
	}

	revisions, err := releaseutil.History(env.Config, opts.Name)
	if err != nil {
		return Response{}, err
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

	return Response{Entries: entries}, nil
}

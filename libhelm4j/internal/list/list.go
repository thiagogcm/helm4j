// Package list implements `helm list` — listing releases in a Kubernetes cluster.
package list

import (
	"fmt"
	"log/slog"

	"helm.sh/helm/v4/pkg/action"

	"github.com/thiagogcm/libhelm4j/internal/bridge"
	"github.com/thiagogcm/libhelm4j/internal/helmenv"
	"github.com/thiagogcm/libhelm4j/internal/helmlog"
	"github.com/thiagogcm/libhelm4j/internal/releaseutil"
)

// Options captures the Helm flags relevant to `helm list`.
type Options struct {
	helmenv.ClusterOpts

	AllNamespaces bool   `json:"allNamespaces,omitempty"`
	Filter        string `json:"filter,omitempty"`
	// States selects releases by status, such as "deployed", or "pending" for
	// every pending status. Empty selects all.
	States      []string `json:"states,omitempty"`
	Limit       int      `json:"limit,omitempty"`
	Offset      int      `json:"offset,omitempty"`
	SortByDate  bool     `json:"sortByDate,omitempty"`
	SortReverse bool     `json:"sortReverse,omitempty"`
	Selector    string   `json:"selector,omitempty"` // label selector
}

// Response is the top-level JSON payload returned across the FFM boundary.
type Response struct {
	Releases []releaseutil.ReleaseInfo `json:"releases"`
}

// Run executes a helm list operation and returns the JSON-encoded response.
func Run(opts Options) (string, error) {
	log := helmlog.Logger().With(slog.String("operation", "list"))

	log.Debug("running helm list")

	states, err := stateMask(opts.States)
	if err != nil {
		return "", err
	}

	connect := helmenv.NewForCluster
	if opts.AllNamespaces {
		connect = helmenv.NewForAllNamespaces
	}
	env, err := connect(opts.ClusterOpts)
	if err != nil {
		return "", fmt.Errorf("bootstrap helm: %w", err)
	}

	client := action.NewList(env.Config)
	client.AllNamespaces = opts.AllNamespaces
	client.Filter = opts.Filter
	client.Limit = opts.Limit
	client.Offset = opts.Offset
	client.ByDate = opts.SortByDate
	client.SortReverse = opts.SortReverse
	client.Selector = opts.Selector
	client.StateMask = states

	releases, err := client.Run()
	if err != nil {
		return "", fmt.Errorf("helm list: %w", err)
	}

	infos := make([]releaseutil.ReleaseInfo, 0, len(releases))
	for _, rel := range releases {
		info, mapErr := releaseutil.MapRelease(rel)
		if mapErr != nil {
			return "", fmt.Errorf("map release: %w", mapErr)
		}
		infos = append(infos, info)
	}

	resp := Response{Releases: infos}
	result, err := bridge.MarshalJSON(resp)
	if err != nil {
		return "", err
	}

	log.Debug("helm list completed", slog.Int("count", len(infos)))
	return result, nil
}

// stateMask converts status names to the filter of Helm's list action.
func stateMask(names []string) (action.ListStates, error) {
	if len(names) == 0 {
		return action.ListAll, nil
	}
	var mask action.ListStates
	for _, name := range names {
		if name == "pending" {
			mask |= action.ListPendingInstall | action.ListPendingUpgrade | action.ListPendingRollback
			continue
		}
		state := mask.FromName(name)
		if state == action.ListUnknown {
			return 0, fmt.Errorf("invalid release state %q", name)
		}
		mask |= state
	}
	return mask, nil
}

// Package test implements `helm test` — running chart test hooks in a release.
package test

import (
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"

	"helm.sh/helm/v4/pkg/action"
	"helm.sh/helm/v4/pkg/release"
	v1release "helm.sh/helm/v4/pkg/release/v1"

	"github.com/thiagogcm/libhelm4j/internal/bridge"
	"github.com/thiagogcm/libhelm4j/internal/helmenv"
	"github.com/thiagogcm/libhelm4j/internal/helmlog"
	"github.com/thiagogcm/libhelm4j/internal/releaseutil"
)

// Options captures the Helm flags relevant to `helm test`.
type Options struct {
	helmenv.ClusterOpts

	Timeout string   `json:"timeout,omitempty"`
	Filter  []string `json:"filter,omitempty"` // hook name filter (include by name)
}

// TestResult captures the outcome of a single test hook.
type TestResult struct {
	Name   string `json:"name"`
	Status string `json:"status"`
}

// Response is the top-level JSON payload returned across the FFM boundary.
type Response struct {
	Release releaseutil.ReleaseInfo `json:"release"`
	Results []TestResult            `json:"results"`
}

// Run executes a helm test operation for the given release name.
func Run(releaseName string, opts Options) (string, error) {
	log := helmlog.Logger().With(
		slog.String("operation", "test"),
		slog.String("releaseName", releaseName),
	)

	if strings.TrimSpace(releaseName) == "" {
		return "", errors.New("release name is required")
	}
	timeout, err := bridge.ParseTimeout(opts.Timeout)
	if err != nil {
		return "", err
	}

	log.Debug("running helm test")

	env, err := helmenv.NewForCluster(opts.ClusterOpts)
	if err != nil {
		return "", fmt.Errorf("bootstrap helm: %w", err)
	}

	client := action.NewReleaseTesting(env.Config)
	client.Namespace = env.Settings.Namespace()
	client.Timeout = timeout
	if len(opts.Filter) > 0 {
		client.Filters[action.IncludeNameFilter] = opts.Filter
	}

	rel, shutdown, err := client.Run(releaseName)
	if shutdown != nil {
		defer shutdown() //nolint:errcheck
	}
	if err != nil {
		return "", fmt.Errorf("helm test: %w", err)
	}

	info, mapErr := releaseutil.MapRelease(rel)
	if mapErr != nil {
		return "", fmt.Errorf("map release: %w", mapErr)
	}

	acc, accErr := release.NewAccessor(rel)
	if accErr != nil {
		return "", fmt.Errorf("create accessor: %w", accErr)
	}

	// Collect the results of the tests that ran. The release also holds the
	// tests that the filter left out, with the outcome of an earlier run.
	// Hook events and phase require the v1 type; [releaseutil.V1Hooks]
	// centralises the type-assertion ladder.
	var results []TestResult
	for h := range releaseutil.V1Hooks(acc.Hooks()) {
		if !slices.Contains(h.Events, v1release.HookTest) {
			continue
		}
		if len(opts.Filter) == 0 || slices.Contains(opts.Filter, h.Name) {
			results = append(results, TestResult{
				Name:   h.Name,
				Status: string(h.LastRun.Phase),
			})
		}
	}

	resp := Response{Release: info, Results: results}
	result, err := bridge.MarshalJSON(resp)
	if err != nil {
		return "", err
	}

	log.Debug("helm test completed successfully", slog.Int("tests", len(results)))
	return result, nil
}

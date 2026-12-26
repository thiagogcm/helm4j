// Package test implements `helm test` — running chart test hooks in a release.
package test

import (
	"context"
	"fmt"
	"slices"

	"helm.sh/helm/v4/pkg/action"
	"helm.sh/helm/v4/pkg/release"
	v1release "helm.sh/helm/v4/pkg/release/v1"

	"github.com/thiagogcm/libhelm4j/internal/helmenv"
	"github.com/thiagogcm/libhelm4j/internal/releaseutil"
)

// Options captures the Helm flags relevant to `helm test`.
type Options struct {
	Name      string `json:"name"`
	Namespace string `json:"namespace,omitempty"`

	Timeout string   `json:"timeout,omitempty"`
	Filter  []string `json:"filter,omitempty"` // hook name filter (include by name)
}

// TestResult captures the outcome of a single test hook.
type TestResult struct {
	Name   string `json:"name"`
	Status string `json:"status"`
}

// Response holds the outcome of the tests that ran.
type Response struct {
	Release releaseutil.ReleaseInfo `json:"release"`
	Results []TestResult            `json:"results"`
}

// Run runs the tests of a release.
func Run(ctx context.Context, env *helmenv.Env, opts Options) (Response, error) {
	timeout, err := helmenv.ParseTimeout(opts.Timeout)
	if err != nil {
		return Response{}, err
	}

	if err := env.Connect(ctx, opts.Namespace); err != nil {
		return Response{}, err
	}

	client := action.NewReleaseTesting(env.Config)
	client.Namespace = env.Namespace
	client.Timeout = timeout
	if len(opts.Filter) > 0 {
		client.Filters[action.IncludeNameFilter] = opts.Filter
	}

	rel, shutdown, err := client.Run(opts.Name)
	if shutdown != nil {
		defer shutdown() //nolint:errcheck
	}
	if err != nil {
		return Response{}, err
	}

	info, mapErr := releaseutil.MapRelease(rel)
	if mapErr != nil {
		return Response{}, fmt.Errorf("map release: %w", mapErr)
	}

	acc, accErr := release.NewAccessor(rel)
	if accErr != nil {
		return Response{}, fmt.Errorf("create accessor: %w", accErr)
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

	return Response{Release: info, Results: results}, nil
}

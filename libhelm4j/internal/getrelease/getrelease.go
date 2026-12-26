// Package getrelease implements `helm get` — retrieving information about
// a named release.
package getrelease

import (
	"context"
	"fmt"

	"helm.sh/helm/v4/pkg/action"
	"helm.sh/helm/v4/pkg/release"

	"github.com/thiagogcm/libhelm4j/internal/helmenv"
	"github.com/thiagogcm/libhelm4j/internal/releaseutil"
)

// Options captures the Helm flags relevant to `helm get`.
type Options struct {
	// Mode is "all", "values", "manifest", "hooks", "notes", or "metadata".
	Mode      string `json:"mode"`
	Name      string `json:"name"`
	Namespace string `json:"namespace,omitempty"`

	Revision  int  `json:"revision,omitempty"`
	AllValues bool `json:"allValues,omitempty"`
}

// HookEntry represents a single Helm hook returned in the hooks response.
type HookEntry struct {
	Name   string   `json:"name"`
	Kind   string   `json:"kind"`
	Path   string   `json:"path"`
	Events []string `json:"events"`
	Weight int      `json:"weight"`
}

// MetadataEntry is the structured metadata for a release.
type MetadataEntry struct {
	Name         string `json:"name"`
	Namespace    string `json:"namespace"`
	Revision     int    `json:"revision"`
	Status       string `json:"status"`
	Chart        string `json:"chart"`
	ChartVersion string `json:"chartVersion"`
	AppVersion   string `json:"appVersion"`
	DeployedAt   string `json:"deployedAt"`
}

// Response holds the parts of a release that the mode selects. The metadata is
// at the root.
type Response struct {
	*MetadataEntry
	Release  *releaseutil.ReleaseInfo `json:"release,omitempty"`
	Values   map[string]any           `json:"values"`
	Manifest string                   `json:"manifest"`
	Hooks    []HookEntry              `json:"hooks"`
	Notes    string                   `json:"notes"`
}

// Run returns the parts of a release that opts.Mode selects.
func Run(ctx context.Context, env *helmenv.Env, opts Options) (Response, error) {
	if err := env.Connect(ctx, opts.Namespace); err != nil {
		return Response{}, err
	}
	switch opts.Mode {
	case "all":
		return getAll(env, opts)
	case "values":
		values, err := fetchValues(env, opts, opts.Revision)
		return Response{Values: values}, err
	case "metadata":
		return getMetadata(env, opts)
	}

	_, accessor, err := fetch(env, opts)
	if err != nil {
		return Response{}, err
	}
	switch opts.Mode {
	case "manifest":
		return Response{Manifest: accessor.Manifest()}, nil
	case "hooks":
		return Response{Hooks: mapHooks(accessor.Hooks())}, nil
	case "notes":
		return Response{Notes: accessor.Notes()}, nil
	default:
		return Response{}, fmt.Errorf("unsupported get mode: %q", opts.Mode)
	}
}

func fetch(env *helmenv.Env, opts Options) (release.Releaser, release.Accessor, error) {
	client := action.NewGet(env.Config)
	client.Version = opts.Revision
	rel, err := client.Run(opts.Name)
	if err != nil {
		return nil, nil, err
	}
	accessor, err := release.NewAccessor(rel)
	return rel, accessor, err
}

func getAll(env *helmenv.Env, opts Options) (Response, error) {
	rel, accessor, err := fetch(env, opts)
	if err != nil {
		return Response{}, err
	}
	info, err := releaseutil.MapRelease(rel)
	if err != nil {
		return Response{}, fmt.Errorf("map release: %w", err)
	}
	values, err := fetchValues(env, opts, info.Revision)
	if err != nil {
		return Response{}, err
	}
	return Response{
		Release:  &info,
		Values:   values,
		Manifest: accessor.Manifest(),
		Notes:    accessor.Notes(),
		Hooks:    mapHooks(accessor.Hooks()),
	}, nil
}

// fetchValues returns the values that the user supplied for a revision, merged
// into the chart's defaults if opts asks for all of them.
func fetchValues(env *helmenv.Env, opts Options, revision int) (map[string]any, error) {
	client := action.NewGetValues(env.Config)
	client.Version = revision
	client.AllValues = opts.AllValues
	return client.Run(opts.Name)
}

func getMetadata(env *helmenv.Env, opts Options) (Response, error) {
	client := action.NewGetMetadata(env.Config)
	client.Version = opts.Revision
	meta, err := client.Run(opts.Name)
	if err != nil {
		return Response{}, err
	}
	return Response{MetadataEntry: &MetadataEntry{
		Name:         meta.Name,
		Namespace:    meta.Namespace,
		Revision:     meta.Revision,
		Status:       meta.Status,
		Chart:        meta.Chart,
		ChartVersion: meta.Version,
		AppVersion:   meta.AppVersion,
		DeployedAt:   meta.DeployedAt,
	}}, nil
}

// mapHooks converts the accessor's hook slice into the serialisable HookEntry
// type. Hook fields beyond Path and Manifest (Name, Kind, Events, Weight) require
// the v1 type, sourced via [releaseutil.V1Hooks].
func mapHooks(hooks []release.Hook) []HookEntry {
	var entries []HookEntry
	for h := range releaseutil.V1Hooks(hooks) {
		events := make([]string, len(h.Events))
		for i, e := range h.Events {
			events[i] = string(e)
		}
		entries = append(entries, HookEntry{
			Name:   h.Name,
			Kind:   h.Kind,
			Path:   h.Path,
			Events: events,
			Weight: h.Weight,
		})
	}
	return entries
}

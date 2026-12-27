package chart

import (
	"context"

	"helm.sh/helm/v4/pkg/action"
	releasev1 "helm.sh/helm/v4/pkg/release/v1"

	"github.com/thiagogcm/libhelm4j/internal/helm"
	"github.com/thiagogcm/libhelm4j/internal/release"
)

// TemplateOptions holds the options of [Template].
type TemplateOptions struct {
	Namespace string      `json:"namespace"`
	Values    helm.Values `json:"values"`
	// APIVersions adds to the ones that templates find in the capabilities.
	APIVersions        []string `json:"apiVersions"`
	IncludeCRDs        bool     `json:"includeCrds"`
	SubchartNotes      bool     `json:"subchartNotes"`
	EnableDNS          bool     `json:"enableDns"`
	UpdateDependencies bool     `json:"updateDependencies"`
}

// TemplateRequest names the release and the chart of [Template].
type TemplateRequest struct {
	Name    string          `json:"name"`
	Chart   helm.Chart      `json:"chart"`
	Options TemplateOptions `json:"options"`
}

// Rendered is what an installation would create.
type Rendered struct {
	Manifest string         `json:"manifest"`
	Hooks    []release.Hook `json:"hooks"`
	Notes    string         `json:"notes"`
}

// Template renders a chart without a connection to a cluster.
func Template(ctx context.Context, env *helm.Env, request TemplateRequest) (*Rendered, error) {
	options := request.Options
	if err := env.ResolveNamespace(options.Namespace); err != nil {
		return nil, err
	}
	loaded, err := env.LoadChart(ctx, request.Chart, options.UpdateDependencies)
	if err != nil {
		return nil, err
	}
	if err := helm.CheckInstallable(loaded); err != nil {
		return nil, err
	}
	values, err := options.Values.Merge()
	if err != nil {
		return nil, err
	}

	client := action.NewInstall(env.Config)
	client.DryRunStrategy = action.DryRunClient
	client.ReleaseName = request.Name
	client.Namespace = env.Namespace
	client.APIVersions = options.APIVersions
	client.IncludeCRDs = options.IncludeCRDs
	client.SubNotes = options.SubchartNotes
	client.EnableDNS = options.EnableDNS
	simulated, err := client.Run(loaded, values)
	if err != nil {
		return nil, err
	}
	rel := release.Of(simulated.(*releasev1.Release))
	return &Rendered{Manifest: rel.Manifest, Hooks: rel.Hooks, Notes: rel.Notes}, nil
}

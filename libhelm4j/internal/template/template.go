// Package template implements `helm template` — client-side chart
// rendering without contacting a Kubernetes cluster.
package template

import (
	"context"
	"fmt"
	"strings"

	"helm.sh/helm/v4/pkg/action"
	releasev1 "helm.sh/helm/v4/pkg/release/v1"

	"github.com/thiagogcm/libhelm4j/internal/helm"
	"github.com/thiagogcm/libhelm4j/internal/release"
)

// Options captures the Helm flags relevant to `helm template`.
type Options struct {
	Name      string     `json:"name"`
	Chart     helm.Chart `json:"chart"`
	Namespace string     `json:"namespace,omitempty"`

	Description              string            `json:"description,omitempty"`
	SkipCRDs                 bool              `json:"skipCrds,omitempty"`
	DisableHooks             bool              `json:"disableHooks,omitempty"`
	DisableOpenAPIValidation bool              `json:"disableOpenApiValidation,omitempty"`
	GenerateName             bool              `json:"generateName,omitempty"`
	NameTemplate             string            `json:"nameTemplate,omitempty"`
	SubNotes                 bool              `json:"subNotes,omitempty"`
	EnableDNS                bool              `json:"enableDns,omitempty"`
	IncludeCRDs              bool              `json:"includeCrds,omitempty"`
	DependencyUpdate         bool              `json:"dependencyUpdate,omitempty"`
	APIVersions              []string          `json:"apiVersions,omitempty"`
	Values                   helm.Values       `json:"values,omitempty"`
	Labels                   map[string]string `json:"labels,omitempty"`
}

// Response holds the rendered release.
type Response struct {
	Release  *release.Release `json:"release"`
	Manifest string           `json:"manifest"`
}

// Run renders a chart.
func Run(ctx context.Context, env *helm.Env, opts Options) (Response, error) {
	if err := env.Connect(ctx, opts.Namespace); err != nil {
		return Response{}, err
	}

	client := action.NewInstall(env.Config)
	client.DryRunStrategy = action.DryRunStrategy("client")
	client.Namespace = env.Namespace
	applyOptions(client, opts)

	var err error
	if client.ReleaseName, err = resolveName(client, opts.Name, opts.Chart.Reference); err != nil {
		return Response{}, err
	}

	ch, err := env.LoadChart(ctx, opts.Chart, opts.DependencyUpdate)
	if err != nil {
		return Response{}, err
	}
	if err := helm.CheckInstallable(ch); err != nil {
		return Response{}, err
	}

	values, err := opts.Values.Merge()
	if err != nil {
		return Response{}, err
	}
	rendered, err := client.Run(ch, values)
	if err != nil {
		return Response{}, err
	}
	rel := release.Of(rendered.(*releasev1.Release))
	return Response{Release: rel, Manifest: renderedManifest(rel, !opts.DisableHooks)}, nil
}

// resolveName returns name, or one derived from the options of client when name is
// empty.
func resolveName(client *action.Install, name, chartRef string) (string, error) {
	args := []string{chartRef}
	if name != "" {
		args = []string{name, chartRef}
	}
	resolved, _, err := client.NameAndChart(args)
	if err != nil {
		return "", fmt.Errorf("resolve release name: %w", err)
	}
	return resolved, nil
}

// renderedManifest returns the resources of rel as one YAML stream. Helm keeps
// hooks apart from the manifest, so they follow it if includeHooks is true.
func renderedManifest(rel *release.Release, includeHooks bool) string {
	if !includeHooks {
		return rel.Manifest
	}
	var manifest strings.Builder
	manifest.WriteString(rel.Manifest)
	for _, hook := range rel.Hooks {
		fmt.Fprintf(&manifest, "---\n# Source: %s\n%s\n", hook.Path, hook.Manifest)
	}
	return manifest.String()
}

func applyOptions(client *action.Install, opts Options) {
	client.Description = opts.Description
	client.SkipCRDs = opts.SkipCRDs
	client.DisableHooks = opts.DisableHooks
	client.DisableOpenAPIValidation = opts.DisableOpenAPIValidation
	client.GenerateName = opts.GenerateName
	client.NameTemplate = opts.NameTemplate
	client.SubNotes = opts.SubNotes
	client.EnableDNS = opts.EnableDNS
	client.IncludeCRDs = opts.IncludeCRDs
	client.Labels = opts.Labels

	if len(opts.APIVersions) > 0 {
		client.APIVersions = opts.APIVersions
	}
}

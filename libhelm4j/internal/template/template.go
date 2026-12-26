// Package template implements `helm template` — client-side chart
// rendering without contacting a Kubernetes cluster.
package template

import (
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"helm.sh/helm/v4/pkg/action"
	"helm.sh/helm/v4/pkg/release"

	"github.com/thiagogcm/libhelm4j/internal/bridge"
	"github.com/thiagogcm/libhelm4j/internal/helmenv"
	"github.com/thiagogcm/libhelm4j/internal/helmlog"
	"github.com/thiagogcm/libhelm4j/internal/releaseutil"
)

// Options captures the Helm flags relevant to `helm template`.
type Options struct {
	helmenv.ClusterOpts

	// Chart resolution (shared with install, upgrade, show, pull)
	helmenv.ChartPathOpts

	// Template behaviour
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
	Values                   map[string]any    `json:"values,omitempty"`
	Labels                   map[string]string `json:"labels,omitempty"`
}

// Response is the top-level JSON payload returned across the FFM boundary.
type Response struct {
	Release  releaseutil.ReleaseInfo `json:"release"`
	Manifest string                  `json:"manifest"`
}

// Run executes a helm template operation for the given release name and chart
// reference. It returns the JSON-encoded response string or an error.
func Run(releaseName, chartRef string, opts Options) (string, error) {
	log := helmlog.Logger().With(
		slog.String("operation", "template"),
		slog.String("releaseName", releaseName),
		slog.String("chartRef", chartRef),
	)

	if strings.TrimSpace(chartRef) == "" {
		return "", errors.New("chart reference is required")
	}

	log.Debug("running helm template")

	env, err := helmenv.NewForChart(opts.ClusterOpts, chartRef, opts.ChartPathOpts)
	if err != nil {
		return "", fmt.Errorf("bootstrap helm: %w", err)
	}

	client := action.NewInstall(env.Config)
	client.DryRunStrategy = action.DryRunStrategy("client")
	client.Namespace = env.Settings.Namespace()
	applyOptions(client, chartRef, opts)

	client.ReleaseName, err = releaseutil.ResolveName(client, releaseName, chartRef)
	if err != nil {
		return "", err
	}

	ch, err := helmenv.LoadCompleteChart(env, chartRef, opts.ChartPathOpts, opts.DependencyUpdate, client)
	if err != nil {
		return "", err
	}
	if err := helmenv.CheckInstallable(ch); err != nil {
		return "", err
	}

	vals := opts.Values
	if vals == nil {
		vals = map[string]any{}
	}

	rel, err := client.Run(ch, vals)
	if err != nil {
		return "", fmt.Errorf("helm template: %w", err)
	}

	info, err := releaseutil.MapRelease(rel)
	if err != nil {
		return "", fmt.Errorf("map release: %w", err)
	}

	manifest, err := renderedManifest(rel, !opts.DisableHooks)
	if err != nil {
		return "", err
	}

	resp := Response{Release: info, Manifest: manifest}
	result, err := bridge.MarshalJSON(resp)
	if err != nil {
		return "", err
	}

	log.Debug("helm template completed successfully")
	return result, nil
}

// renderedManifest returns the resources of rel as one YAML stream. Helm keeps
// hooks apart from the manifest, so they follow it if includeHooks is true.
func renderedManifest(rel release.Releaser, includeHooks bool) (string, error) {
	accessor, err := release.NewAccessor(rel)
	if err != nil {
		return "", fmt.Errorf("read release: %w", err)
	}
	if !includeHooks {
		return accessor.Manifest(), nil
	}
	var manifest strings.Builder
	manifest.WriteString(accessor.Manifest())
	for hook := range releaseutil.V1Hooks(accessor.Hooks()) {
		fmt.Fprintf(&manifest, "---\n# Source: %s\n%s\n", hook.Path, hook.Manifest)
	}
	return manifest.String(), nil
}

func applyOptions(client *action.Install, chartRef string, opts Options) {
	opts.ChartPathOpts.ApplyTo(&client.ChartPathOptions, chartRef)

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

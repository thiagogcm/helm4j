// Package pull implements `helm pull` — downloading a chart to local disk.
package pull

import (
	"context"

	"helm.sh/helm/v4/pkg/action"

	"github.com/thiagogcm/libhelm4j/internal/helmenv"
)

// Options captures the Helm flags relevant to `helm pull`.
type Options struct {
	Chart string `json:"chart"`

	// Chart resolution (shared with install, upgrade, template, show)
	helmenv.ChartPathOpts

	// Pull behaviour
	Untar    bool   `json:"untar,omitempty"`
	UntarDir string `json:"untarDir,omitempty"`
	DestDir  string `json:"destDir,omitempty"`
}

// Response holds the text that Helm prints.
type Response struct {
	Output string `json:"output"`
}

// Run downloads a chart.
func Run(_ context.Context, env *helmenv.Env, opts Options) (Response, error) {
	if err := env.ConnectChartRegistry(opts.Chart, opts.ChartPathOpts); err != nil {
		return Response{}, err
	}

	client := action.NewPull(action.WithConfig(env.Config))
	client.Settings = env.Settings

	opts.ChartPathOpts.ApplyTo(&client.ChartPathOptions, opts.Chart)

	// Pull-specific
	client.Untar = opts.Untar
	if opts.UntarDir != "" {
		client.UntarDir = opts.UntarDir
	}
	if opts.DestDir != "" {
		client.DestDir = opts.DestDir
	}

	output, err := client.Run(opts.Chart)
	return Response{Output: output}, err
}

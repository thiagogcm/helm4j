// Package push implements `helm push` — uploading a chart to an OCI registry.
package push

import (
	"context"
	"strings"

	"helm.sh/helm/v4/pkg/action"

	"github.com/thiagogcm/libhelm4j/internal/helm"
)

// Options captures the Helm flags relevant to `helm push`.
type Options struct {
	Chart  string `json:"chart"`
	Remote string `json:"remote"`

	TLS helm.TLS `json:"tls,omitzero"`
}

// Response holds the text that Helm prints.
type Response struct {
	Output string `json:"output"`
}

// Run uploads a chart archive.
func Run(_ context.Context, env *helm.Env, opts Options) (Response, error) {
	// The registry client reports the pushed reference and digest here; the push
	// action itself returns no output.
	var output strings.Builder
	if err := env.ConnectRegistry(helm.RegistryOptions{
		TLS: opts.TLS,
		Out: &output,
	}); err != nil {
		return Response{}, err
	}

	client := action.NewPushWithOpts(action.WithPushConfig(env.Config))
	client.Settings = env.Settings

	_, err := client.Run(opts.Chart, opts.Remote)
	return Response{Output: output.String()}, err
}

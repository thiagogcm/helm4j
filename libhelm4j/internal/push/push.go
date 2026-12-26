// Package push implements `helm push` — uploading a chart to an OCI registry.
package push

import (
	"context"
	"strings"

	"helm.sh/helm/v4/pkg/action"

	"github.com/thiagogcm/libhelm4j/internal/helmenv"
)

// Options captures the Helm flags relevant to `helm push`.
type Options struct {
	Chart  string `json:"chart"`
	Remote string `json:"remote"`

	PlainHTTP             bool   `json:"plainHttp,omitempty"`
	InsecureSkipTLSVerify bool   `json:"insecureSkipTlsVerify,omitempty"`
	CertFile              string `json:"certFile,omitempty"`
	KeyFile               string `json:"keyFile,omitempty"`
	CaFile                string `json:"caFile,omitempty"`
}

// Response holds the text that Helm prints.
type Response struct {
	Output string `json:"output"`
}

// Run uploads a chart archive.
func Run(_ context.Context, env *helmenv.Env, opts Options) (Response, error) {
	// The registry client reports the pushed reference and digest here; the push
	// action itself returns no output.
	var output strings.Builder
	if err := env.ConnectRegistry(helmenv.RegistryOptions{
		CertFile:              opts.CertFile,
		KeyFile:               opts.KeyFile,
		CaFile:                opts.CaFile,
		InsecureSkipTLSVerify: opts.InsecureSkipTLSVerify,
		PlainHTTP:             opts.PlainHTTP,
		Out:                   &output,
	}); err != nil {
		return Response{}, err
	}

	client := action.NewPushWithOpts(action.WithPushConfig(env.Config))
	client.Settings = env.Settings

	_, err := client.Run(opts.Chart, opts.Remote)
	return Response{Output: output.String()}, err
}

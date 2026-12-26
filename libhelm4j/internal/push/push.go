// Package push implements `helm push` — uploading a chart to an OCI registry.
package push

import (
	"fmt"
	"log/slog"
	"strings"

	"helm.sh/helm/v4/pkg/action"

	"github.com/thiagogcm/libhelm4j/internal/bridge"
	"github.com/thiagogcm/libhelm4j/internal/helmenv"
	"github.com/thiagogcm/libhelm4j/internal/helmlog"
)

// Options captures the Helm flags relevant to `helm push`.
type Options struct {
	PlainHTTP             bool   `json:"plainHttp,omitempty"`
	InsecureSkipTLSVerify bool   `json:"insecureSkipTlsVerify,omitempty"`
	CertFile              string `json:"certFile,omitempty"`
	KeyFile               string `json:"keyFile,omitempty"`
	CaFile                string `json:"caFile,omitempty"`
}

// Response is the top-level JSON payload returned across the FFI boundary.
type Response struct {
	Output string `json:"output"`
}

// Run executes a helm push of chartRef to remote and returns the JSON-encoded
// response string or an error.
func Run(chartRef, remote string, opts Options) (string, error) {
	log := helmlog.Logger().With(
		slog.String("operation", "push"),
		slog.String("chartRef", chartRef),
		slog.String("remote", remote),
	)

	if chartRef == "" {
		return "", fmt.Errorf("chart reference is required")
	}
	if remote == "" {
		return "", fmt.Errorf("remote registry URL is required")
	}

	log.Debug("running helm push")

	env, err := helmenv.New()
	if err != nil {
		return "", fmt.Errorf("bootstrap helm: %w", err)
	}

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
		return "", err
	}

	client := action.NewPushWithOpts(action.WithPushConfig(env.Config))
	client.Settings = env.Settings

	if _, err := client.Run(chartRef, remote); err != nil {
		return "", fmt.Errorf("helm push: %w", err)
	}

	resp := Response{Output: output.String()}
	result, err := bridge.MarshalJSON(resp)
	if err != nil {
		return "", err
	}

	log.Debug("helm push completed successfully")
	return result, nil
}

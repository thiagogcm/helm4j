package chart

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"helm.sh/helm/v4/pkg/action"
	chartutil "helm.sh/helm/v4/pkg/chart/v2/util"
	"helm.sh/helm/v4/pkg/registry"

	"github.com/thiagogcm/libhelm4j/internal/helm"
)

// PullOptions holds the options of [Pull].
type PullOptions struct {
	Unpack bool `json:"unpack"`
}

// PullRequest names the chart and the destination of [Pull].
type PullRequest struct {
	Chart     helm.Chart  `json:"chart"`
	Directory string      `json:"directory"`
	Options   PullOptions `json:"options"`
}

// Pull downloads a chart into a directory, which it creates if necessary. It
// returns the path of the archive or, with the option Unpack, of the chart directory.
func Pull(_ context.Context, env *helm.Env, request PullRequest) (string, error) {
	if err := env.ConnectChartRegistry(request.Chart); err != nil {
		return "", err
	}
	if err := os.MkdirAll(request.Directory, 0o755); err != nil {
		return "", err
	}
	// Helm does not tell the name of the file that it saves, so the file goes to
	// a directory of its own first.
	staging, err := os.MkdirTemp(request.Directory, ".pull-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(staging)

	client := action.NewPull(action.WithConfig(env.Config))
	client.Settings = env.Settings
	request.Chart.ApplyTo(&client.ChartPathOptions)
	client.DestDir = staging
	if _, err := client.Run(request.Chart.Reference); err != nil {
		return "", err
	}
	// The entries are in the order of their names, so the archive comes before its
	// provenance file.
	entries, err := os.ReadDir(staging)
	if err != nil {
		return "", err
	}
	if request.Options.Unpack {
		unpacked := filepath.Join(staging, "unpacked")
		if err := chartutil.ExpandFile(unpacked, filepath.Join(staging, entries[0].Name())); err != nil {
			return "", err
		}
		staging = unpacked
		if entries, err = os.ReadDir(staging); err != nil {
			return "", err
		}
	}
	for _, entry := range entries {
		if err := os.Rename(filepath.Join(staging, entry.Name()), filepath.Join(request.Directory, entry.Name())); err != nil {
			return "", err
		}
	}
	return filepath.Join(request.Directory, entries[0].Name()), nil
}

// PushOptions holds the options of [Push].
type PushOptions struct {
	Credentials helm.Credentials `json:"credentials"`
	TLS         helm.TLS         `json:"tls"`
}

// PushRequest names the archive and the destination of [Push].
type PushRequest struct {
	Archive string `json:"archive"`
	// Registry is an oci:// reference without the name of the chart.
	Registry string      `json:"registry"`
	Options  PushOptions `json:"options"`
}

// Pushed identifies a chart in a registry.
type Pushed struct {
	Reference string `json:"reference"`
	Digest    string `json:"digest"`
}

// Push uploads the archive of a chart to an OCI registry.
func Push(_ context.Context, env *helm.Env, request PushRequest) (*Pushed, error) {
	host, err := registry.GetRegistryHost(request.Registry)
	if err != nil {
		return nil, err
	}
	// Helm's action returns nothing. Its registry client prints the result.
	var output strings.Builder
	if err := env.ConnectRegistry(helm.RegistryOptions{
		TLS:            request.Options.TLS,
		Credentials:    request.Options.Credentials,
		CredentialHost: host,
		Out:            &output,
	}); err != nil {
		return nil, err
	}
	client := action.NewPushWithOpts(action.WithPushConfig(env.Config))
	client.Settings = env.Settings
	if _, err := client.Run(request.Archive, request.Registry); err != nil {
		return nil, err
	}
	var pushed Pushed
	if _, err := fmt.Sscanf(output.String(), "Pushed: %s\nDigest: %s\n", &pushed.Reference, &pushed.Digest); err != nil {
		return nil, fmt.Errorf("read the result of the push: %w", err)
	}
	pushed.Reference = registry.OCIScheme + "://" + pushed.Reference
	return &pushed, nil
}

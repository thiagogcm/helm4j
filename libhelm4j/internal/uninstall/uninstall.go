// Package uninstall implements `helm uninstall` — removing a release from
// a Kubernetes cluster.
package uninstall

import (
	"context"
	"fmt"

	"helm.sh/helm/v4/pkg/action"
	"helm.sh/helm/v4/pkg/kube"

	"github.com/thiagogcm/libhelm4j/internal/helmenv"
	"github.com/thiagogcm/libhelm4j/internal/releaseutil"
)

// Options captures the Helm flags relevant to `helm uninstall`.
type Options struct {
	Name      string `json:"name"`
	Namespace string `json:"namespace,omitempty"`

	DryRun              bool   `json:"dryRun,omitempty"`
	DisableHooks        bool   `json:"disableHooks,omitempty"`
	KeepHistory         bool   `json:"keepHistory,omitempty"`
	IgnoreNotFound      bool   `json:"ignoreNotFound,omitempty"`
	Timeout             string `json:"timeout,omitempty"`
	Description         string `json:"description,omitempty"`
	Wait                string `json:"wait,omitempty"`
	DeletionPropagation string `json:"deletionPropagation,omitempty"`
}

// Response describes the release that is gone.
type Response struct {
	// Release is nil when there was no release to uninstall.
	Release *releaseutil.ReleaseInfo `json:"release,omitempty"`
	Info    string                   `json:"info"`
}

// Run uninstalls a release.
func Run(ctx context.Context, env *helmenv.Env, opts Options) (Response, error) {
	timeout, err := helmenv.ParseTimeout(opts.Timeout)
	if err != nil {
		return Response{}, err
	}
	// Helm falls back to background deletion for a value that it does not know.
	switch opts.DeletionPropagation {
	case "", "background", "foreground", "orphan":
	default:
		return Response{}, fmt.Errorf("invalid deletion propagation %q: must be one of \"background\", \"foreground\", \"orphan\"", opts.DeletionPropagation)
	}

	if err := env.Connect(ctx, opts.Namespace); err != nil {
		return Response{}, err
	}

	client := action.NewUninstall(env.Config)
	client.DryRun = opts.DryRun
	client.DisableHooks = opts.DisableHooks
	client.KeepHistory = opts.KeepHistory
	client.IgnoreNotFound = opts.IgnoreNotFound
	client.Description = opts.Description
	client.DeletionPropagation = opts.DeletionPropagation

	if opts.Wait != "" {
		client.WaitStrategy = kube.WaitStrategy(opts.Wait)
	}
	client.Timeout = timeout

	result, err := client.Run(opts.Name)
	if err != nil {
		return Response{}, err
	}
	// Helm returns no result if there is no release and IgnoreNotFound is set.
	if result == nil {
		return Response{}, nil
	}
	info, err := releaseutil.MapResult(result.Release, nil)
	return Response{Release: info, Info: result.Info}, err
}

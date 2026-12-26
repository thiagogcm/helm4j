// Package uninstall implements `helm uninstall` — removing a release from
// a Kubernetes cluster.
package uninstall

import (
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"helm.sh/helm/v4/pkg/action"
	"helm.sh/helm/v4/pkg/kube"

	"github.com/thiagogcm/libhelm4j/internal/bridge"
	"github.com/thiagogcm/libhelm4j/internal/helmenv"
	"github.com/thiagogcm/libhelm4j/internal/helmlog"
	"github.com/thiagogcm/libhelm4j/internal/releaseutil"
)

// Options captures the Helm flags relevant to `helm uninstall`.
type Options struct {
	helmenv.ClusterOpts

	DryRun              bool   `json:"dryRun,omitempty"`
	DisableHooks        bool   `json:"disableHooks,omitempty"`
	KeepHistory         bool   `json:"keepHistory,omitempty"`
	IgnoreNotFound      bool   `json:"ignoreNotFound,omitempty"`
	Timeout             string `json:"timeout,omitempty"`
	Description         string `json:"description,omitempty"`
	Wait                string `json:"wait,omitempty"`
	DeletionPropagation string `json:"deletionPropagation,omitempty"`
}

// Response is the top-level JSON payload returned across the FFM boundary.
type Response struct {
	// Release is nil when there was no release to uninstall.
	Release *releaseutil.ReleaseInfo `json:"release,omitempty"`
	Info    string                   `json:"info"`
}

// Run executes a helm uninstall operation for the given release name.
func Run(releaseName string, opts Options) (string, error) {
	log := helmlog.Logger().With(
		slog.String("operation", "uninstall"),
		slog.String("releaseName", releaseName),
	)

	if strings.TrimSpace(releaseName) == "" {
		return "", errors.New("release name is required")
	}
	timeout, err := bridge.ParseTimeout(opts.Timeout)
	if err != nil {
		return "", err
	}
	// Helm falls back to background deletion for a value that it does not know.
	switch opts.DeletionPropagation {
	case "", "background", "foreground", "orphan":
	default:
		return "", fmt.Errorf("invalid deletion propagation %q: must be one of \"background\", \"foreground\", \"orphan\"", opts.DeletionPropagation)
	}

	if err := bridge.ValidateWaitStrategy(opts.Wait); err != nil {
		return "", err
	}

	log.Debug("running helm uninstall")

	env, err := helmenv.NewForCluster(opts.ClusterOpts)
	if err != nil {
		return "", fmt.Errorf("bootstrap helm: %w", err)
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

	res, err := client.Run(releaseName)
	if err != nil {
		return "", fmt.Errorf("helm uninstall: %w", err)
	}

	// Helm v4's action.Uninstall returns (nil, nil) when IgnoreNotFound is set
	// and the release does not exist. Treat that as a no-op success so the
	// caller sees a Response without a release rather than a panic.
	if res == nil {
		return bridge.MarshalJSON(Response{})
	}

	resp := Response{Info: res.Info}
	if res.Release != nil {
		info, mapErr := releaseutil.MapRelease(res.Release)
		if mapErr != nil {
			return "", fmt.Errorf("map release: %w", mapErr)
		}
		resp.Release = &info
	}

	result, err := bridge.MarshalJSON(resp)
	if err != nil {
		return "", err
	}

	log.Debug("helm uninstall completed successfully")
	return result, nil
}

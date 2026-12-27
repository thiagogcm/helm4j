package release

import (
	"context"
	"errors"
	"strings"

	"helm.sh/helm/v4/pkg/action"
	"helm.sh/helm/v4/pkg/storage/driver"

	"github.com/thiagogcm/libhelm4j/internal/helm"
)

// UninstallOptions holds the options of [Uninstall].
type UninstallOptions struct {
	DryRun         bool         `json:"dryRun"`
	WaitMode       WaitMode     `json:"waitMode"`
	Timeout        helm.Timeout `json:"timeout"`
	Description    string       `json:"description"`
	DisableHooks   bool         `json:"disableHooks"`
	KeepHistory    bool         `json:"keepHistory"`
	IgnoreNotFound bool         `json:"ignoreNotFound"`
	// DeletionPropagation is the name of a Java enum constant. Helm deletes in the
	// background without one.
	DeletionPropagation string `json:"deletionPropagation"`
}

// UninstallRequest names the release of [Uninstall].
type UninstallRequest struct {
	Target
	Options UninstallOptions `json:"options"`
}

// Uninstall removes a release. The result is nil if there was none and the options
// allow that.
func Uninstall(ctx context.Context, env *helm.Env, request UninstallRequest) (*Summary, error) {
	if err := env.Connect(ctx, request.Namespace); err != nil {
		return nil, err
	}
	options := request.Options
	client := action.NewUninstall(env.Config)
	client.DryRun = options.DryRun
	client.WaitStrategy = options.WaitMode.strategy()
	client.WaitOptions = helm.WaitOptions()
	client.Timeout = options.Timeout.OrDefault()
	client.Description = options.Description
	client.DisableHooks = options.DisableHooks
	client.KeepHistory = options.KeepHistory
	client.DeletionPropagation = strings.ToLower(options.DeletionPropagation)

	response, err := client.Run(request.Name)
	// Helm's own IgnoreNotFound field also hides a storage that cannot be read.
	if options.IgnoreNotFound && errors.Is(err, driver.ErrReleaseNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	rel, err := v1(response.Release)
	if err != nil {
		return nil, err
	}
	summary := summarize(rel)
	return &summary, nil
}

package release

import (
	"context"

	"helm.sh/helm/v4/pkg/action"

	"github.com/thiagogcm/libhelm4j/internal/helm"
)

// RollbackOptions holds the options of [Rollback].
type RollbackOptions struct {
	// Revision is the one to return to. Zero selects the previous one.
	Revision         int           `json:"revision"`
	DryRun           DryRun        `json:"dryRun"`
	WaitMode         WaitMode      `json:"waitMode"`
	WaitForJobs      bool          `json:"waitForJobs"`
	Timeout          helm.Timeout  `json:"timeout"`
	Description      string        `json:"description"`
	DisableHooks     bool          `json:"disableHooks"`
	ApplyStrategy    ApplyStrategy `json:"applyStrategy"`
	CleanupOnFailure bool          `json:"cleanupOnFailure"`
	MaxHistory       int           `json:"maxHistory"`
}

// RollbackRequest names the release of [Rollback].
type RollbackRequest struct {
	Target
	Options RollbackOptions `json:"options"`
}

// Rollback returns a release to an earlier revision. The result is the revision
// that this created or, for a dry run, the unchanged current one.
func Rollback(ctx context.Context, env *helm.Env, request RollbackRequest) (*Release, error) {
	if err := env.Connect(ctx, request.Namespace); err != nil {
		return nil, err
	}
	options := request.Options
	client := action.NewRollback(env.Config)
	client.Version = options.Revision
	client.DryRunStrategy = options.DryRun.strategy()
	client.WaitStrategy = options.WaitMode.strategy()
	client.WaitOptions = helm.WaitOptions()
	client.WaitForJobs = options.WaitForJobs
	client.Timeout = options.Timeout.OrDefault()
	client.Description = options.Description
	client.DisableHooks = options.DisableHooks
	client.ForceReplace = options.ApplyStrategy == clientSideReplace
	client.ServerSideApply = options.ApplyStrategy.serverSideApply()
	client.ForceConflicts = options.ApplyStrategy == serverSideForceConflicts
	client.CleanupOnFail = options.CleanupOnFailure
	client.MaxHistory = options.MaxHistory
	if err := client.Run(request.Name); err != nil {
		return nil, err
	}
	return current(env, request.Name)
}

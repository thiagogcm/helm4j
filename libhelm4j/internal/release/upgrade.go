package release

import (
	"context"
	"errors"

	"helm.sh/helm/v4/pkg/action"
	"helm.sh/helm/v4/pkg/chart"
	"helm.sh/helm/v4/pkg/release/common"
	"helm.sh/helm/v4/pkg/storage/driver"

	"github.com/thiagogcm/libhelm4j/internal/helm"
)

// ValuesPolicy selects what an upgrade does with the values of the current
// revision. Without one, Helm drops them if the upgrade supplies values, and keeps
// them otherwise.
type ValuesPolicy string

const (
	resetValues          ValuesPolicy = "RESET"
	reuseValues          ValuesPolicy = "REUSE"
	resetThenReuseValues ValuesPolicy = "RESET_THEN_REUSE"
)

// UpgradeOptions holds the options of [Upgrade].
type UpgradeOptions struct {
	DeployOptions
	InstallIfMissing bool         `json:"installIfMissing"`
	CleanupOnFailure bool         `json:"cleanupOnFailure"`
	MaxHistory       int          `json:"maxHistory"`
	ValuesPolicy     ValuesPolicy `json:"valuesPolicy"`
}

// UpgradeRequest names the release and the chart of [Upgrade].
type UpgradeRequest struct {
	Target
	Chart   helm.Chart     `json:"chart"`
	Options UpgradeOptions `json:"options"`
}

// Upgrade upgrades a release. After a failed upgrade, it returns the release that
// the failure left behind along with the error.
func Upgrade(ctx context.Context, env *helm.Env, request UpgradeRequest) (*Release, error) {
	if err := env.Connect(ctx, request.Namespace); err != nil {
		return nil, err
	}
	loaded, err := env.LoadChart(ctx, request.Chart, request.Options.UpdateDependencies)
	if err != nil {
		return nil, err
	}

	// The Install field of Helm's action is only informational. Its caller has to
	// install the chart, like the Helm CLI does in pkg/cmd/upgrade.go.
	if request.Options.InstallIfMissing {
		revisions, err := history(env, request.Name)
		if err != nil && !errors.Is(err, driver.ErrReleaseNotFound) {
			return nil, err
		}
		uninstalled := len(revisions) > 0 && orZero(revisions[len(revisions)-1].Info).Status == common.StatusUninstalled
		if len(revisions) == 0 || uninstalled {
			// Helm reuses the name of an uninstalled release only for a replacement.
			return install(env, request.Name, loaded, InstallOptions{request.Options.DeployOptions, uninstalled})
		}
	}
	return upgrade(env, request.Name, loaded, request.Options)
}

func upgrade(env *helm.Env, name string, loaded chart.Charter, options UpgradeOptions) (*Release, error) {
	values, err := options.Values.Merge()
	if err != nil {
		return nil, err
	}
	if options.RollbackOnFailure {
		env.KeepCleanup()
	}

	client := action.NewUpgrade(env.Config)
	client.Namespace = env.Namespace
	client.DryRunStrategy = options.DryRun.strategy()
	client.WaitStrategy = options.WaitMode.strategy()
	client.WaitOptions = helm.WaitOptions()
	client.WaitForJobs = options.WaitForJobs
	client.Timeout = options.Timeout.OrDefault()
	client.Description = options.Description
	client.RollbackOnFailure = options.RollbackOnFailure
	client.SkipCRDs = options.SkipCRDs
	client.DisableHooks = options.DisableHooks
	client.DisableOpenAPIValidation = options.DisableOpenAPIValidation
	client.ForceReplace = options.ApplyStrategy == clientSideReplace
	client.ServerSideApply = options.ApplyStrategy.serverSideApply()
	client.ForceConflicts = options.ApplyStrategy == serverSideForceConflicts
	client.SubNotes = options.SubchartNotes
	client.EnableDNS = options.EnableDNS
	client.TakeOwnership = options.TakeOwnership
	client.Labels = options.Labels
	client.CleanupOnFail = options.CleanupOnFailure
	client.MaxHistory = options.MaxHistory
	client.ResetValues = options.ValuesPolicy == resetValues
	client.ReuseValues = options.ValuesPolicy == reuseValues
	client.ResetThenReuseValues = options.ValuesPolicy == resetThenReuseValues
	return outcome(client.Run(name, loaded, values))
}

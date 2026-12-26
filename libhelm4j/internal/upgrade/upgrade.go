// Package upgrade implements `helm upgrade` — upgrading an existing release
// to a new chart version or with new values.
package upgrade

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"helm.sh/helm/v4/pkg/action"
	"helm.sh/helm/v4/pkg/chart"
	"helm.sh/helm/v4/pkg/kube"
	"helm.sh/helm/v4/pkg/release"
	"helm.sh/helm/v4/pkg/release/common"
	"helm.sh/helm/v4/pkg/storage/driver"

	"github.com/thiagogcm/libhelm4j/internal/helmenv"
	"github.com/thiagogcm/libhelm4j/internal/releaseutil"
)

// Options captures the Helm flags relevant to `helm upgrade`.
type Options struct {
	Name      string `json:"name"`
	Chart     string `json:"chart"`
	Namespace string `json:"namespace,omitempty"`

	// Chart resolution (shared with install, template, show, pull)
	helmenv.ChartPathOpts

	// Upgrade behaviour
	Install                  bool   `json:"install,omitempty"`
	CreateNamespace          bool   `json:"createNamespace,omitempty"`
	DryRun                   string `json:"dryRun,omitempty"`
	Wait                     string `json:"wait,omitempty"`
	WaitForJobs              bool   `json:"waitForJobs,omitempty"`
	Timeout                  string `json:"timeout,omitempty"`
	Description              string `json:"description,omitempty"`
	RollbackOnFailure        bool   `json:"rollbackOnFailure,omitempty"`
	SkipCRDs                 bool   `json:"skipCrds,omitempty"`
	DisableHooks             bool   `json:"disableHooks,omitempty"`
	DisableOpenAPIValidation bool   `json:"disableOpenApiValidation,omitempty"`
	ForceReplace             bool   `json:"forceReplace,omitempty"`
	ForceConflicts           bool   `json:"forceConflicts,omitempty"`
	ServerSideApply          *bool  `json:"serverSideApply,omitempty"`
	SubNotes                 bool   `json:"subNotes,omitempty"`
	EnableDNS                bool   `json:"enableDns,omitempty"`
	TakeOwnership            bool   `json:"takeOwnership,omitempty"`
	CleanupOnFail            bool   `json:"cleanupOnFail,omitempty"`
	MaxHistory               int    `json:"maxHistory,omitempty"`
	ReuseValues              bool   `json:"reuseValues,omitempty"`
	ResetValues              bool   `json:"resetValues,omitempty"`
	ResetThenReuseValues     bool   `json:"resetThenReuseValues,omitempty"`
	DependencyUpdate         bool   `json:"dependencyUpdate,omitempty"`

	Values map[string]any    `json:"values,omitempty"`
	Labels map[string]string `json:"labels,omitempty"`
}

// Run upgrades a release. After a failed upgrade, it returns the release that the
// failure left behind along with the error.
func Run(ctx context.Context, env *helmenv.Env, opts Options) (*releaseutil.ReleaseInfo, error) {
	timeout, err := helmenv.ParseTimeout(opts.Timeout)
	if err != nil {
		return nil, err
	}
	if err := env.ConnectForChart(ctx, opts.Namespace, opts.Chart, opts.ChartPathOpts); err != nil {
		return nil, err
	}

	client := action.NewUpgrade(env.Config)
	client.Namespace = env.Namespace
	client.Timeout = timeout
	applyOptions(client, opts)
	if opts.RollbackOnFailure {
		env.KeepCleanup()
	}

	ch, err := env.LoadCompleteChart(ctx, opts.Chart, opts.ChartPathOpts, opts.DependencyUpdate, client)
	if err != nil {
		return nil, err
	}

	vals := opts.Values
	if vals == nil {
		vals = map[string]any{}
	}

	// The Install field of Helm's action is only informational. Its caller has to
	// install the chart, like the Helm CLI does in pkg/cmd/upgrade.go.
	if opts.Install {
		found, err := lookUp(env, opts.Name)
		if err != nil {
			return nil, err
		}
		if found != current {
			return releaseutil.MapResult(install(env, client, found == uninstalled, ch, vals, opts))
		}
	}
	return releaseutil.MapResult(client.Run(opts.Name, ch, vals))
}

// state tells whether there is a release to upgrade.
type state int

const (
	current state = iota
	missing
	uninstalled
)

func lookUp(env *helmenv.Env, name string) (state, error) {
	revisions, err := releaseutil.History(env.Config, name)
	switch {
	case errors.Is(err, driver.ErrReleaseNotFound):
		return missing, nil
	case err != nil:
		return missing, fmt.Errorf("history lookup: %w", err)
	case len(revisions) > 0 && revisions[len(revisions)-1].Status == common.StatusUninstalled.String():
		return uninstalled, nil
	default:
		return current, nil
	}
}

// install installs the chart with the options of an upgrade.
func install(env *helmenv.Env, upgrade *action.Upgrade, replace bool, ch chart.Charter, vals map[string]any, opts Options) (release.Releaser, error) {
	if err := helmenv.CheckInstallable(ch); err != nil {
		return nil, err
	}
	client := action.NewInstall(env.Config)
	mapUpgradeToInstall(client, upgrade, opts)
	client.ReleaseName = opts.Name
	// Helm reuses the name of an uninstalled release only for a replacement.
	client.Replace = replace
	return client.Run(ch, vals)
}

// mapUpgradeToInstall copies applicable upgrade options to an install action.
func mapUpgradeToInstall(inst *action.Install, upgrade *action.Upgrade, opts Options) {
	inst.ChartPathOptions = upgrade.ChartPathOptions
	inst.DryRunStrategy = upgrade.DryRunStrategy
	inst.WaitStrategy = upgrade.WaitStrategy
	inst.WaitForJobs = upgrade.WaitForJobs
	inst.Namespace = upgrade.Namespace
	inst.Timeout = upgrade.Timeout
	inst.Description = upgrade.Description
	inst.SkipCRDs = upgrade.SkipCRDs
	inst.DisableHooks = upgrade.DisableHooks
	inst.DisableOpenAPIValidation = upgrade.DisableOpenAPIValidation
	inst.SubNotes = upgrade.SubNotes
	inst.EnableDNS = upgrade.EnableDNS
	inst.TakeOwnership = upgrade.TakeOwnership
	inst.Labels = upgrade.Labels
	inst.RollbackOnFailure = upgrade.RollbackOnFailure
	inst.ForceReplace = upgrade.ForceReplace
	inst.ForceConflicts = upgrade.ForceConflicts
	// A new release has no earlier apply method to keep, so "auto" applies on
	// the server, like the default of an install.
	inst.ServerSideApply = upgrade.ServerSideApply != "false"
	inst.CreateNamespace = opts.CreateNamespace
}

func applyOptions(client *action.Upgrade, opts Options) {
	opts.ChartPathOpts.ApplyTo(&client.ChartPathOptions, opts.Chart)

	client.Install = opts.Install
	client.WaitForJobs = opts.WaitForJobs
	client.Description = opts.Description
	client.RollbackOnFailure = opts.RollbackOnFailure
	client.SkipCRDs = opts.SkipCRDs
	client.DisableHooks = opts.DisableHooks
	client.DisableOpenAPIValidation = opts.DisableOpenAPIValidation
	client.ForceReplace = opts.ForceReplace
	client.ForceConflicts = opts.ForceConflicts
	if opts.ServerSideApply != nil {
		client.ServerSideApply = strconv.FormatBool(*opts.ServerSideApply)
	}
	client.SubNotes = opts.SubNotes
	client.EnableDNS = opts.EnableDNS
	client.TakeOwnership = opts.TakeOwnership
	client.CleanupOnFail = opts.CleanupOnFail
	client.MaxHistory = opts.MaxHistory
	client.ReuseValues = opts.ReuseValues
	client.ResetValues = opts.ResetValues
	client.ResetThenReuseValues = opts.ResetThenReuseValues
	client.Labels = opts.Labels

	if opts.DryRun != "" {
		client.DryRunStrategy = action.DryRunStrategy(opts.DryRun)
	}
	if opts.Wait != "" {
		client.WaitStrategy = kube.WaitStrategy(opts.Wait)
	}
}

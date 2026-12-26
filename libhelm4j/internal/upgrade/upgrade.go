// Package upgrade implements `helm upgrade` — upgrading an existing release
// to a new chart version or with new values.
package upgrade

import (
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"

	"helm.sh/helm/v4/pkg/action"
	"helm.sh/helm/v4/pkg/chart"
	"helm.sh/helm/v4/pkg/kube"
	"helm.sh/helm/v4/pkg/release/common"
	"helm.sh/helm/v4/pkg/storage/driver"

	"github.com/thiagogcm/libhelm4j/internal/bridge"
	"github.com/thiagogcm/libhelm4j/internal/helmenv"
	"github.com/thiagogcm/libhelm4j/internal/helmlog"
	"github.com/thiagogcm/libhelm4j/internal/releaseutil"
)

// Options captures the Helm flags relevant to `helm upgrade`.
type Options struct {
	helmenv.ClusterOpts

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

// Response is the top-level JSON payload returned across the FFM boundary.
type Response struct {
	Release releaseutil.ReleaseInfo `json:"release"`
}

// Run executes a helm upgrade operation for the given release name and chart
// reference. It returns the JSON-encoded response string or an error.
func Run(releaseName, chartRef string, opts Options) (string, error) {
	log := helmlog.Logger().With(
		slog.String("operation", "upgrade"),
		slog.String("releaseName", releaseName),
		slog.String("chartRef", chartRef),
	)

	if strings.TrimSpace(releaseName) == "" {
		return "", errors.New("release name is required")
	}
	if strings.TrimSpace(chartRef) == "" {
		return "", errors.New("chart reference is required")
	}
	timeout, err := bridge.ParseTimeout(opts.Timeout)
	if err != nil {
		return "", err
	}
	if err := bridge.ValidateWaitStrategy(opts.Wait); err != nil {
		return "", err
	}

	log.Debug("running helm upgrade")

	env, err := helmenv.NewForChart(opts.ClusterOpts, chartRef, opts.ChartPathOpts)
	if err != nil {
		return "", fmt.Errorf("bootstrap helm: %w", err)
	}

	client := action.NewUpgrade(env.Config)
	client.Namespace = env.Settings.Namespace()
	client.Timeout = timeout
	applyOptions(client, chartRef, opts)

	ch, err := helmenv.LoadCompleteChart(env, chartRef, opts.ChartPathOpts, opts.DependencyUpdate, client)
	if err != nil {
		return "", err
	}

	vals := opts.Values
	if vals == nil {
		vals = map[string]any{}
	}

	// When install=true, check release history and fall back to install
	// if the release does not exist. The Upgrade.Install field in the Helm
	// SDK is informational only — the actual fallback must be done here,
	// mirroring what the Helm CLI does in pkg/cmd/upgrade.go.
	if opts.Install {
		rel, fallbackErr := installFallback(env, client, releaseName, ch, vals, opts)
		if fallbackErr == nil {
			// Fallback to install succeeded — return the install result.
			if rel != nil {
				return marshalResponse(rel)
			}
			// rel == nil means history exists, proceed with normal upgrade.
		} else {
			return "", fallbackErr
		}
	}

	rel, err := client.Run(releaseName, ch, vals)
	if err != nil {
		return "", fmt.Errorf("helm upgrade: %w", err)
	}

	return marshalResponse(rel)
}

func marshalResponse(rel any) (string, error) {
	info, err := releaseutil.MapRelease(rel)
	if err != nil {
		return "", fmt.Errorf("map release: %w", err)
	}

	resp := Response{Release: info}
	return bridge.MarshalJSON(resp)
}

// installFallback checks whether the release already exists. If it does not
// (or its last revision is uninstalled), it performs an install and returns the
// resulting release. If the release exists, it returns (nil, nil) to signal the caller
// should proceed with a normal upgrade.
func installFallback(env *helmenv.Env, upgradeClient *action.Upgrade, releaseName string, ch chart.Charter, vals map[string]any, opts Options) (any, error) {
	revisions, err := releaseutil.History(env.Config, releaseName)
	notFound := errors.Is(err, driver.ErrReleaseNotFound)
	if err != nil && !notFound {
		return nil, fmt.Errorf("history lookup: %w", err)
	}
	uninstalled := len(revisions) > 0 && revisions[len(revisions)-1].Status == common.StatusUninstalled.String()
	if !notFound && !uninstalled {
		// Release exists — caller should proceed with normal upgrade.
		return nil, nil
	}

	if err := helmenv.CheckInstallable(ch); err != nil {
		return nil, err
	}

	inst := action.NewInstall(env.Config)
	mapUpgradeToInstall(inst, upgradeClient, opts)
	inst.ReleaseName = releaseName
	// Helm reuses the name of an uninstalled release only for a replacement.
	inst.Replace = uninstalled

	rel, err := inst.Run(ch, vals)
	if err != nil {
		return nil, fmt.Errorf("helm install (via upgrade --install): %w", err)
	}
	return rel, nil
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

func applyOptions(client *action.Upgrade, chartRef string, opts Options) {
	opts.ChartPathOpts.ApplyTo(&client.ChartPathOptions, chartRef)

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

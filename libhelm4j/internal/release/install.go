package release

import (
	"context"

	"helm.sh/helm/v4/pkg/action"
	"helm.sh/helm/v4/pkg/chart"

	"github.com/thiagogcm/libhelm4j/internal/helm"
)

// DeployOptions holds the options that an install and an upgrade share.
type DeployOptions struct {
	Values                   helm.Values       `json:"values"`
	CreateNamespace          bool              `json:"createNamespace"`
	DryRun                   DryRun            `json:"dryRun"`
	WaitMode                 WaitMode          `json:"waitMode"`
	WaitForJobs              bool              `json:"waitForJobs"`
	Timeout                  helm.Timeout      `json:"timeout"`
	Description              string            `json:"description"`
	RollbackOnFailure        bool              `json:"rollbackOnFailure"`
	SkipCRDs                 bool              `json:"skipCrds"`
	DisableHooks             bool              `json:"disableHooks"`
	DisableOpenAPIValidation bool              `json:"disableOpenApiValidation"`
	ApplyStrategy            ApplyStrategy     `json:"applyStrategy"`
	SubchartNotes            bool              `json:"subchartNotes"`
	EnableDNS                bool              `json:"enableDns"`
	TakeOwnership            bool              `json:"takeOwnership"`
	UpdateDependencies       bool              `json:"updateDependencies"`
	Labels                   map[string]string `json:"labels"`
}

// InstallOptions holds the options of [Install].
type InstallOptions struct {
	DeployOptions
	// Replace reuses the name of an uninstalled release that kept its history.
	Replace bool `json:"replace"`
}

// InstallRequest names the release and the chart of [Install].
type InstallRequest struct {
	Target
	Chart   helm.Chart     `json:"chart"`
	Options InstallOptions `json:"options"`
}

// Install installs a chart. After a failed install, it returns the release that
// the failure left behind along with the error.
func Install(ctx context.Context, env *helm.Env, request InstallRequest) (*Release, error) {
	if err := env.Connect(ctx, request.Namespace); err != nil {
		return nil, err
	}
	loaded, err := env.LoadChart(ctx, request.Chart, request.Options.UpdateDependencies)
	if err != nil {
		return nil, err
	}
	return install(env, request.Name, loaded, request.Options)
}

func install(env *helm.Env, name string, loaded chart.Charter, options InstallOptions) (*Release, error) {
	if err := helm.CheckInstallable(loaded); err != nil {
		return nil, err
	}
	values, err := options.Values.Merge()
	if err != nil {
		return nil, err
	}
	if options.RollbackOnFailure {
		env.KeepCleanup()
	}

	client := action.NewInstall(env.Config)
	client.ReleaseName = name
	client.Namespace = env.Namespace
	client.CreateNamespace = options.CreateNamespace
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
	client.ServerSideApply = options.ApplyStrategy.serverSideApply() != "false"
	client.ForceConflicts = options.ApplyStrategy == serverSideForceConflicts
	client.SubNotes = options.SubchartNotes
	client.EnableDNS = options.EnableDNS
	client.TakeOwnership = options.TakeOwnership
	client.Labels = options.Labels
	client.Replace = options.Replace
	return outcome(client.Run(loaded, values))
}

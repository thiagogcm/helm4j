// Package install implements `helm install` — installing a chart into a
// Kubernetes cluster via the Helm SDK action layer.
package install

import (
	"context"

	"helm.sh/helm/v4/pkg/action"
	"helm.sh/helm/v4/pkg/kube"

	"github.com/thiagogcm/libhelm4j/internal/helmenv"
	"github.com/thiagogcm/libhelm4j/internal/releaseutil"
)

// Options captures the Helm flags relevant to `helm install`.
type Options struct {
	Name      string `json:"name"`
	Chart     string `json:"chart"`
	Namespace string `json:"namespace,omitempty"`

	// Chart resolution (shared with upgrade, template, show, pull)
	helmenv.ChartPathOpts

	// Install behaviour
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
	Replace                  bool   `json:"replace,omitempty"`
	GenerateName             bool   `json:"generateName,omitempty"`
	NameTemplate             string `json:"nameTemplate,omitempty"`
	SubNotes                 bool   `json:"subNotes,omitempty"`
	EnableDNS                bool   `json:"enableDns,omitempty"`
	TakeOwnership            bool   `json:"takeOwnership,omitempty"`
	DependencyUpdate         bool   `json:"dependencyUpdate,omitempty"`

	// Values — a pre-merged values map from the caller.
	Values map[string]any    `json:"values,omitempty"`
	Labels map[string]string `json:"labels,omitempty"`
}

// Run installs a chart. After a failed install, it returns the release that the
// failure left behind along with the error.
func Run(ctx context.Context, env *helmenv.Env, opts Options) (*releaseutil.ReleaseInfo, error) {
	timeout, err := helmenv.ParseTimeout(opts.Timeout)
	if err != nil {
		return nil, err
	}
	if err := env.ConnectForChart(ctx, opts.Namespace, opts.Chart, opts.ChartPathOpts); err != nil {
		return nil, err
	}

	client := action.NewInstall(env.Config)
	client.Namespace = env.Namespace
	client.Timeout = timeout
	applyOptions(client, opts)
	if opts.RollbackOnFailure {
		env.KeepCleanup()
	}

	client.ReleaseName, err = releaseutil.ResolveName(client, opts.Name, opts.Chart)
	if err != nil {
		return nil, err
	}

	ch, err := env.LoadCompleteChart(ctx, opts.Chart, opts.ChartPathOpts, opts.DependencyUpdate, client)
	if err != nil {
		return nil, err
	}
	if err := helmenv.CheckInstallable(ch); err != nil {
		return nil, err
	}

	vals := opts.Values
	if vals == nil {
		vals = map[string]any{}
	}
	return releaseutil.MapResult(client.Run(ch, vals))
}

func applyOptions(client *action.Install, opts Options) {
	opts.ChartPathOpts.ApplyTo(&client.ChartPathOptions, opts.Chart)

	client.CreateNamespace = opts.CreateNamespace
	client.WaitForJobs = opts.WaitForJobs
	client.Description = opts.Description
	client.RollbackOnFailure = opts.RollbackOnFailure
	client.SkipCRDs = opts.SkipCRDs
	client.DisableHooks = opts.DisableHooks
	client.DisableOpenAPIValidation = opts.DisableOpenAPIValidation
	client.ForceReplace = opts.ForceReplace
	client.ForceConflicts = opts.ForceConflicts
	if opts.ServerSideApply != nil {
		client.ServerSideApply = *opts.ServerSideApply
	}
	client.Replace = opts.Replace
	client.GenerateName = opts.GenerateName
	client.NameTemplate = opts.NameTemplate
	client.SubNotes = opts.SubNotes
	client.EnableDNS = opts.EnableDNS
	client.TakeOwnership = opts.TakeOwnership
	client.Labels = opts.Labels

	if opts.DryRun != "" {
		client.DryRunStrategy = action.DryRunStrategy(opts.DryRun)
	}

	if opts.Wait != "" {
		client.WaitStrategy = kube.WaitStrategy(opts.Wait)
	}
}

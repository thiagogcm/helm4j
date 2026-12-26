// Package rollback implements `helm rollback` — rolling back a release
// to a previous revision.
package rollback

import (
	"context"
	"strconv"

	"helm.sh/helm/v4/pkg/action"
	"helm.sh/helm/v4/pkg/kube"

	"github.com/thiagogcm/libhelm4j/internal/helmenv"
	"github.com/thiagogcm/libhelm4j/internal/releaseutil"
)

// Options captures the Helm flags relevant to `helm rollback`.
type Options struct {
	Name      string `json:"name"`
	Namespace string `json:"namespace,omitempty"`

	Revision        int    `json:"revision,omitempty"`
	Description     string `json:"description,omitempty"`
	DryRun          string `json:"dryRun,omitempty"`
	Timeout         string `json:"timeout,omitempty"`
	Wait            string `json:"wait,omitempty"`
	WaitForJobs     bool   `json:"waitForJobs,omitempty"`
	DisableHooks    bool   `json:"disableHooks,omitempty"`
	ForceReplace    bool   `json:"forceReplace,omitempty"`
	ForceConflicts  bool   `json:"forceConflicts,omitempty"`
	ServerSideApply *bool  `json:"serverSideApply,omitempty"`
	CleanupOnFail   bool   `json:"cleanupOnFail,omitempty"`
	MaxHistory      int    `json:"maxHistory,omitempty"`
}

// Run rolls a release back and returns the revision that this created.
func Run(ctx context.Context, env *helmenv.Env, opts Options) (*releaseutil.ReleaseInfo, error) {
	timeout, err := helmenv.ParseTimeout(opts.Timeout)
	if err != nil {
		return nil, err
	}

	if err := env.Connect(ctx, opts.Namespace); err != nil {
		return nil, err
	}

	client := action.NewRollback(env.Config)
	client.Version = opts.Revision
	client.Description = opts.Description
	client.DisableHooks = opts.DisableHooks
	client.ForceReplace = opts.ForceReplace
	client.ForceConflicts = opts.ForceConflicts
	client.CleanupOnFail = opts.CleanupOnFail
	client.MaxHistory = opts.MaxHistory
	client.WaitForJobs = opts.WaitForJobs

	if opts.ServerSideApply != nil {
		client.ServerSideApply = strconv.FormatBool(*opts.ServerSideApply)
	}
	if opts.DryRun != "" {
		client.DryRunStrategy = action.DryRunStrategy(opts.DryRun)
	}
	if opts.Wait != "" {
		client.WaitStrategy = kube.WaitStrategy(opts.Wait)
	}
	client.Timeout = timeout

	if err := client.Run(opts.Name); err != nil {
		return nil, err
	}
	return releaseutil.MapResult(action.NewStatus(env.Config).Run(opts.Name))
}

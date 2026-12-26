// Package status implements `helm status` — checking the deployment status
// of a release.
package status

import (
	"context"

	"helm.sh/helm/v4/pkg/action"

	"github.com/thiagogcm/libhelm4j/internal/helmenv"
	"github.com/thiagogcm/libhelm4j/internal/releaseutil"
)

// Options captures the Helm flags relevant to `helm status`.
type Options struct {
	Name      string `json:"name"`
	Namespace string `json:"namespace,omitempty"`

	Revision int `json:"revision,omitempty"`
}

// Run returns a release.
func Run(ctx context.Context, env *helmenv.Env, opts Options) (*releaseutil.ReleaseInfo, error) {
	if err := env.Connect(ctx, opts.Namespace); err != nil {
		return nil, err
	}
	client := action.NewStatus(env.Config)
	client.Version = opts.Revision
	return releaseutil.MapResult(client.Run(opts.Name))
}

// Package version reports the versions of the native library and of what it is
// built with.
package version

import (
	"context"
	"runtime"
	"runtime/debug"

	"github.com/thiagogcm/libhelm4j/internal/helmenv"
)

// Options is empty.
type Options struct{}

// Info holds the versions.
type Info struct {
	Version     string `json:"version"`
	GoVersion   string `json:"goVersion"`
	HelmVersion string `json:"helmVersion"`
}

// Run returns the versions.
func Run(context.Context, *helmenv.Env, Options) (Info, error) {
	info := Info{GoVersion: runtime.Version()}
	if build, ok := debug.ReadBuildInfo(); ok {
		info.Version = build.Main.Version
		for _, dependency := range build.Deps {
			if dependency.Path == "helm.sh/helm/v4" {
				info.HelmVersion = dependency.Version
			}
		}
	}
	return info, nil
}

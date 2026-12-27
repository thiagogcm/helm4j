package helm

import (
	"context"
	"runtime"
	"runtime/debug"
)

// VersionInfo holds the versions of the native library and of what it is built
// with.
type VersionInfo struct {
	Version     string `json:"version"`
	GoVersion   string `json:"goVersion"`
	HelmVersion string `json:"helmVersion"`
}

// Version returns the versions.
func Version(context.Context, *Env, struct{}) (VersionInfo, error) {
	info := VersionInfo{GoVersion: runtime.Version()}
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

package chart

import (
	"cmp"
	"context"

	"helm.sh/helm/v4/pkg/action"

	"github.com/thiagogcm/libhelm4j/internal/helm"
)

// PackageOptions holds the options of [Package].
type PackageOptions struct {
	Version    string `json:"version"`
	AppVersion string `json:"appVersion"`
	// Destination is a directory. Empty selects the working directory.
	Destination        string `json:"destination"`
	UpdateDependencies bool   `json:"updateDependencies"`
	// SigningKey is the name of a key in Keyring. Empty creates no signature.
	SigningKey     string `json:"signingKey"`
	Keyring        string `json:"keyring"`
	PassphraseFile string `json:"passphraseFile"`
}

// PackageRequest names the chart directory of [Package].
type PackageRequest struct {
	Directory string         `json:"directory"`
	Options   PackageOptions `json:"options"`
}

// Package creates the archive of a chart and returns its path.
func Package(_ context.Context, env *helm.Env, request PackageRequest) (string, error) {
	options := request.Options
	// Helm's action ignores its own DependencyUpdate field and leaves the update
	// to the caller.
	if options.UpdateDependencies {
		if err := updateDependencies(env, request.Directory, helm.DependencyOptions{}); err != nil {
			return "", err
		}
	}
	modified, err := helm.SourceDateEpoch()
	if err != nil {
		return "", err
	}
	client := action.NewPackage()
	client.SourceDateEpoch = modified
	client.Version = options.Version
	client.AppVersion = options.AppVersion
	// Helm resolves "." to an absolute path, but not an empty destination.
	client.Destination = cmp.Or(options.Destination, ".")
	client.Sign = options.SigningKey != ""
	client.Key = options.SigningKey
	client.Keyring = options.Keyring
	client.PassphraseFile = options.PassphraseFile
	return client.Run(request.Directory, nil)
}

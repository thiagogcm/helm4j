// Package pkg implements `helm package` — packaging a chart directory into a .tgz archive.
package pkg

import (
	"cmp"
	"context"
	"errors"

	"helm.sh/helm/v4/pkg/action"

	"github.com/thiagogcm/libhelm4j/internal/helm"
)

// Options captures the Helm flags relevant to `helm package`.
type Options struct {
	Path string `json:"path"`

	Version          string   `json:"version,omitempty"`
	AppVersion       string   `json:"appVersion,omitempty"`
	Destination      string   `json:"destination,omitempty"`
	DependencyUpdate bool     `json:"dependencyUpdate,omitempty"`
	Sign             bool     `json:"sign,omitempty"`
	Key              string   `json:"key,omitempty"`
	Keyring          string   `json:"keyring,omitempty"`
	PassphraseFile   string   `json:"passphraseFile,omitempty"`
	TLS              helm.TLS `json:"tls,omitzero"`
}

// Response names the archive.
type Response struct {
	Path string `json:"path"`
}

// Run packages a chart directory.
func Run(_ context.Context, env *helm.Env, opts Options) (Response, error) {
	if opts.Sign && (opts.Key == "" || opts.Keyring == "") {
		return Response{}, errors.New("signing a chart requires a key and a keyring")
	}

	// Helm's package action ignores its own DependencyUpdate field and leaves the
	// update to the caller.
	if opts.DependencyUpdate {
		if err := updateDependencies(env, opts); err != nil {
			return Response{}, err
		}
	}

	client := action.NewPackage()
	client.Version = opts.Version
	client.AppVersion = opts.AppVersion
	// Helm resolves "." to an absolute path, but not an empty destination.
	client.Destination = cmp.Or(opts.Destination, ".")
	client.Sign = opts.Sign
	client.Key = opts.Key
	client.Keyring = opts.Keyring
	client.PassphraseFile = opts.PassphraseFile

	path, err := client.Run(opts.Path, nil)
	return Response{Path: path}, err
}

func updateDependencies(env *helm.Env, opts Options) error {
	if err := env.ConnectRegistry(helm.RegistryOptions{
		TLS: opts.TLS,
	}); err != nil {
		return err
	}
	return env.UpdateDependencies(opts.Path, opts.Keyring)
}

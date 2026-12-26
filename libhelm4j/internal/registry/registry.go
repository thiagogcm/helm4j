// Package registry implements `helm registry login` and `helm registry logout`.
package registry

import (
	"context"
	"io"

	"helm.sh/helm/v4/pkg/action"

	"github.com/thiagogcm/libhelm4j/internal/helmenv"
)

// Options captures the authentication and TLS settings for registry operations.
type Options struct {
	Hostname string `json:"hostname"`

	Username  string `json:"username,omitempty"`
	Password  string `json:"password,omitempty"`
	CertFile  string `json:"certFile,omitempty"`
	KeyFile   string `json:"keyFile,omitempty"`
	CaFile    string `json:"caFile,omitempty"`
	Insecure  bool   `json:"insecure,omitempty"`
	PlainHTTP bool   `json:"plainHttp,omitempty"`
}

// Response is empty, because Helm reports nothing.
type Response struct{}

// Login checks credentials for a registry and saves them.
func Login(_ context.Context, env *helmenv.Env, opts Options) (Response, error) {
	// Helm's own TLS login options panic on an unreadable certificate file, so the
	// client is built with the TLS settings instead.
	if err := env.ConnectRegistry(helmenv.RegistryOptions{
		CertFile:              opts.CertFile,
		KeyFile:               opts.KeyFile,
		CaFile:                opts.CaFile,
		InsecureSkipTLSVerify: opts.Insecure,
	}); err != nil {
		return Response{}, err
	}
	return Response{}, action.NewRegistryLogin(env.Config).Run(
		io.Discard, opts.Hostname, opts.Username, opts.Password,
		action.WithInsecure(opts.Insecure),
		action.WithPlainHTTPLogin(opts.PlainHTTP),
	)
}

// Logout removes the saved credentials for a registry.
func Logout(_ context.Context, env *helmenv.Env, opts Options) (Response, error) {
	if err := env.ConnectRegistry(helmenv.RegistryOptions{}); err != nil {
		return Response{}, err
	}
	return Response{}, action.NewRegistryLogout(env.Config).Run(io.Discard, opts.Hostname)
}

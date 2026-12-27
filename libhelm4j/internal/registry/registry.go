// Package registry implements `helm registry login` and `helm registry logout`.
package registry

import (
	"context"
	"io"

	"helm.sh/helm/v4/pkg/action"

	"github.com/thiagogcm/libhelm4j/internal/helm"
)

// Options captures the authentication and TLS settings for registry operations.
type Options struct {
	Hostname string `json:"hostname"`

	Credentials helm.Credentials `json:"credentials,omitzero"`
	TLS         helm.TLS         `json:"tls,omitzero"`
}

// Response is empty, because Helm reports nothing.
type Response struct{}

// Login checks credentials for a registry and saves them.
func Login(_ context.Context, env *helm.Env, opts Options) (Response, error) {
	// Helm's own TLS login options panic on an unreadable certificate file, so the
	// client is built with the TLS settings instead.
	if err := env.ConnectRegistry(helm.RegistryOptions{
		TLS: opts.TLS,
	}); err != nil {
		return Response{}, err
	}
	return Response{}, action.NewRegistryLogin(env.Config).Run(
		io.Discard, opts.Hostname, opts.Credentials.Username, opts.Credentials.Password,
		action.WithInsecure(opts.TLS.InsecureSkipTLSVerification),
		action.WithPlainHTTPLogin(opts.TLS.PlainHTTP),
	)
}

// Logout removes the saved credentials for a registry.
func Logout(_ context.Context, env *helm.Env, opts Options) (Response, error) {
	if err := env.ConnectRegistry(helm.RegistryOptions{}); err != nil {
		return Response{}, err
	}
	return Response{}, action.NewRegistryLogout(env.Config).Run(io.Discard, opts.Hostname)
}

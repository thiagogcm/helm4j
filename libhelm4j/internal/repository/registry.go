package repository

import (
	"context"

	"helm.sh/helm/v4/pkg/action"

	"github.com/thiagogcm/libhelm4j/internal/helm"
)

// LoginRequest holds the registry and the credentials of [Login].
type LoginRequest struct {
	Host        string           `json:"host"`
	Credentials helm.Credentials `json:"credentials"`
	Options     helm.TLS         `json:"options"`
}

// Login checks credentials for an OCI registry and saves them.
func Login(ctx context.Context, env *helm.Env, request LoginRequest) error {
	// The client of a registry reads all saved credentials when it is created, and
	// writes its copy back.
	unlock, err := lockFile(ctx, env.Settings.RegistryConfig)
	if err != nil {
		return err
	}
	defer unlock()
	// Helm's own TLS login options panic on an unreadable certificate file, so the
	// client is built with the TLS settings instead.
	if err := env.ConnectRegistry(helm.RegistryOptions{TLS: request.Options}); err != nil {
		return err
	}
	return action.NewRegistryLogin(env.Config).Run(
		nil, request.Host, request.Credentials.Username, request.Credentials.Password,
		action.WithInsecure(request.Options.InsecureSkipTLSVerification),
		action.WithPlainHTTPLogin(request.Options.PlainHTTP),
	)
}

// LogoutRequest names the registry of [Logout].
type LogoutRequest struct {
	Host string `json:"host"`
}

// Logout deletes the saved credentials of an OCI registry.
func Logout(ctx context.Context, env *helm.Env, request LogoutRequest) error {
	unlock, err := lockFile(ctx, env.Settings.RegistryConfig)
	if err != nil {
		return err
	}
	defer unlock()
	if err := env.ConnectRegistry(helm.RegistryOptions{}); err != nil {
		return err
	}
	return action.NewRegistryLogout(env.Config).Run(nil, request.Host)
}

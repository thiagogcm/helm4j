// Package dependency implements `helm dependency`, which manages the charts that
// a chart depends on.
package dependency

import (
	"context"
	"strings"

	"helm.sh/helm/v4/pkg/action"
	"helm.sh/helm/v4/pkg/downloader"
	"helm.sh/helm/v4/pkg/getter"

	"github.com/thiagogcm/libhelm4j/internal/helmenv"
)

// Options captures the Helm flags relevant to `helm dependency`.
type Options struct {
	Path string `json:"path"`

	SkipRefresh           bool   `json:"skipRefresh,omitempty"`
	Verify                bool   `json:"verify,omitempty"`
	Keyring               string `json:"keyring,omitempty"`
	PlainHTTP             bool   `json:"plainHttp,omitempty"`
	InsecureSkipTLSVerify bool   `json:"insecureSkipTlsVerify,omitempty"`
	CertFile              string `json:"certFile,omitempty"`
	KeyFile               string `json:"keyFile,omitempty"`
	CaFile                string `json:"caFile,omitempty"`
	Username              string `json:"username,omitempty"`
	Password              string `json:"password,omitempty"`
	// PassCredentialsAll sends Username and Password to every registry that the
	// chart's dependencies name. Without it they reach none of them, because the
	// chart, not the caller, chooses those registries.
	PassCredentialsAll bool `json:"passCredentialsAll,omitempty"`
}

// Response holds the text that Helm prints.
type Response struct {
	Output string `json:"output"`
}

// List describes the dependencies that a chart declares.
func List(_ context.Context, _ *helmenv.Env, opts Options) (Response, error) {
	var output strings.Builder
	err := action.NewDependency().List(opts.Path, &output)
	return Response{Output: output.String()}, err
}

// Build downloads the dependencies that the lock file of a chart names.
func Build(_ context.Context, env *helmenv.Env, opts Options) (Response, error) {
	return download(env, opts, (*downloader.Manager).Build)
}

// Update downloads the newest dependencies that a chart allows, and writes its
// lock file.
func Update(_ context.Context, env *helmenv.Env, opts Options) (Response, error) {
	return download(env, opts, (*downloader.Manager).Update)
}

func download(env *helmenv.Env, opts Options, run func(*downloader.Manager) error) (Response, error) {
	if err := env.ConnectRegistry(helmenv.RegistryOptions{
		CertFile:              opts.CertFile,
		KeyFile:               opts.KeyFile,
		CaFile:                opts.CaFile,
		InsecureSkipTLSVerify: opts.InsecureSkipTLSVerify,
		PlainHTTP:             opts.PlainHTTP,
		Username:              opts.Username,
		Password:              opts.Password,
		PassCredentialsAll:    opts.PassCredentialsAll,
	}); err != nil {
		return Response{}, err
	}

	var output strings.Builder
	manager := &downloader.Manager{
		Out:              &output,
		ChartPath:        opts.Path,
		Keyring:          opts.Keyring,
		SkipUpdate:       opts.SkipRefresh,
		Getters:          getter.Getters(),
		RegistryClient:   env.Config.RegistryClient,
		RepositoryConfig: env.Settings.RepositoryConfig,
		RepositoryCache:  env.Settings.RepositoryCache,
		ContentCache:     env.Settings.ContentCache,
		Debug:            env.Settings.Debug,
	}
	if opts.Verify {
		manager.Verify = downloader.VerifyAlways
		manager.Keyring = helmenv.VerificationKeyring(opts.Keyring)
	}
	err := run(manager)
	return Response{Output: output.String()}, err
}

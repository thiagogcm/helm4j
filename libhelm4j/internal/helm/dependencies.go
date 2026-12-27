package helm

import (
	"fmt"

	"helm.sh/helm/v4/pkg/downloader"
	"helm.sh/helm/v4/pkg/getter"
)

// DependencyOptions tells how to download the dependencies of a chart.
type DependencyOptions struct {
	// SkipRefresh uses the cached indexes of the repositories.
	SkipRefresh bool   `json:"skipRefresh"`
	Verify      bool   `json:"verify"`
	Keyring     string `json:"keyring"`
	// TLS applies to OCI registries. A repository has its own settings.
	TLS TLS `json:"tls"`
}

// UpdateDependencies downloads the latest dependencies that the chart in
// directory allows into its charts/ directory, and writes its lock file. It uses
// the registry client that the caller has connected.
func (e *Env) UpdateDependencies(directory string, options DependencyOptions) error {
	if err := e.dependencyManager(directory, options).Update(); err != nil {
		return fmt.Errorf("update dependencies: %w", err)
	}
	return nil
}

// BuildDependencies is like [Env.UpdateDependencies], but keeps the versions of
// the lock file.
func (e *Env) BuildDependencies(directory string, options DependencyOptions) error {
	if err := e.dependencyManager(directory, options).Build(); err != nil {
		return fmt.Errorf("build dependencies: %w", err)
	}
	return nil
}

func (e *Env) dependencyManager(directory string, options DependencyOptions) *downloader.Manager {
	manager := &downloader.Manager{
		Out:              printer{e.Log},
		ChartPath:        directory,
		SkipUpdate:       options.SkipRefresh,
		Getters:          getter.All(e.Settings),
		RegistryClient:   e.Config.RegistryClient,
		RepositoryConfig: e.Settings.RepositoryConfig,
		RepositoryCache:  e.Settings.RepositoryCache,
		ContentCache:     e.Settings.ContentCache,
		Debug:            e.Settings.Debug,
	}
	if options.Verify {
		manager.Verify = downloader.VerifyAlways
		manager.Keyring = VerificationKeyring(options.Keyring)
	}
	return manager
}

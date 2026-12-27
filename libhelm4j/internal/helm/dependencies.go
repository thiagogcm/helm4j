package helm

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"helm.sh/helm/v4/pkg/downloader"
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
// directory allows into its charts/ directory, and writes its lock file.
func (e *Env) UpdateDependencies(directory string, options DependencyOptions) error {
	manager, err := e.dependencyManager(directory, options)
	if err != nil {
		return err
	}
	if err := manager.Update(); err != nil {
		return fmt.Errorf("update dependencies: %w", err)
	}
	return nil
}

// BuildDependencies is like [Env.UpdateDependencies], but keeps the versions of
// the lock file.
func (e *Env) BuildDependencies(directory string, options DependencyOptions) error {
	manager, err := e.dependencyManager(directory, options)
	if err != nil {
		return err
	}
	if err := manager.Build(); err != nil {
		return fmt.Errorf("build dependencies: %w", err)
	}
	return nil
}

func (e *Env) dependencyManager(directory string, options DependencyOptions) (*downloader.Manager, error) {
	modified, err := SourceDateEpoch()
	if err != nil {
		return nil, err
	}
	registryClient, err := e.buildRegistryClient(RegistryOptions{TLS: options.TLS})
	if err != nil {
		return nil, fmt.Errorf("registry client: %w", err)
	}
	manager := &downloader.Manager{
		Out:              printer{e.Log},
		ChartPath:        directory,
		SkipUpdate:       options.SkipRefresh,
		Getters:          e.Getters(),
		RegistryClient:   registryClient,
		RepositoryConfig: e.Settings.RepositoryConfig,
		RepositoryCache:  e.Settings.RepositoryCache,
		ContentCache:     e.Settings.ContentCache,
		Debug:            e.Settings.Debug,
		SourceDateEpoch:  modified,
	}
	if options.Verify {
		manager.Verify = downloader.VerifyAlways
		manager.Keyring = VerificationKeyring(options.Keyring)
	}
	return manager, nil
}

// SourceDateEpoch returns the time that the files in new archives get, or nil to
// keep their own. Like for other build tools, the variable SOURCE_DATE_EPOCH holds
// it in seconds, which makes the archives reproducible.
func SourceDateEpoch() (*time.Time, error) {
	value := os.Getenv("SOURCE_DATE_EPOCH")
	if value == "" {
		return nil, nil
	}
	seconds, err := strconv.ParseUint(value, 10, 63)
	if err != nil {
		return nil, fmt.Errorf("read SOURCE_DATE_EPOCH: %w", err)
	}
	return new(time.Unix(int64(seconds), 0).UTC()), nil
}

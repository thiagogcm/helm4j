package helm

import (
	"fmt"
	"io"

	"helm.sh/helm/v4/pkg/downloader"
	"helm.sh/helm/v4/pkg/getter"
)

// UpdateDependencies downloads the declared dependencies of the chart
// directory at chartPath into its charts/ directory.
func (e *Env) UpdateDependencies(chartPath, keyring string) error {
	manager := &downloader.Manager{
		Out:              io.Discard,
		ChartPath:        chartPath,
		Keyring:          keyring,
		Getters:          getter.All(e.Settings),
		RegistryClient:   e.Config.RegistryClient,
		RepositoryConfig: e.Settings.RepositoryConfig,
		RepositoryCache:  e.Settings.RepositoryCache,
		ContentCache:     e.Settings.ContentCache,
		Debug:            e.Settings.Debug,
	}
	if err := manager.Update(); err != nil {
		return fmt.Errorf("update dependencies: %w", err)
	}
	return nil
}

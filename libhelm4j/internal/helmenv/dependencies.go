package helmenv

import (
	"cmp"
	"context"
	"fmt"
	"io"

	"helm.sh/helm/v4/pkg/action"
	"helm.sh/helm/v4/pkg/chart"
	"helm.sh/helm/v4/pkg/chart/loader"
	"helm.sh/helm/v4/pkg/downloader"
	"helm.sh/helm/v4/pkg/getter"
)

// LoadCompleteChart resolves and loads chartRef like [LocateAndLoadChart], and
// makes sure that the chart holds every dependency that it declares. When
// some are missing, it downloads them if update is true and fails otherwise.
// It fails if ctx ended meanwhile, because Helm's downloads do not notice that.
func (e *Env) LoadCompleteChart(ctx context.Context, chartRef string, opts ChartPathOpts, update bool, locator ChartLocator) (chart.Charter, error) {
	ch, err := e.loadCompleteChart(chartRef, opts, update, locator)
	return ch, cmp.Or(err, ctx.Err())
}

func (e *Env) loadCompleteChart(chartRef string, opts ChartPathOpts, update bool, locator ChartLocator) (chart.Charter, error) {
	chartPath, ch, err := LocateAndLoadChart(chartRef, e.Settings, locator)
	if err != nil {
		return nil, err
	}

	accessor, err := chart.NewAccessor(ch)
	if err != nil {
		return nil, fmt.Errorf("read chart metadata: %w", err)
	}
	missing := action.CheckDependencies(ch, accessor.MetaDependencies())
	if missing == nil {
		return ch, nil
	}
	if !update {
		return nil, fmt.Errorf("missing chart dependencies: %w; run 'helm dependency build' or set dependencyUpdate", missing)
	}

	if err := e.UpdateDependencies(chartPath, opts.Keyring); err != nil {
		return nil, err
	}
	ch, err = loader.Load(chartPath)
	if err != nil {
		return nil, fmt.Errorf("reload chart after dependency update: %w", err)
	}
	return ch, nil
}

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

// CheckInstallable returns an error for a chart that has no release of its
// own, such as a library chart.
func CheckInstallable(ch chart.Charter) error {
	accessor, err := chart.NewAccessor(ch)
	if err != nil {
		return fmt.Errorf("read chart metadata: %w", err)
	}
	switch chartType := accessor.MetadataAsMap()["Type"]; chartType {
	case "", "application":
		return nil
	default:
		return fmt.Errorf("%s charts are not installable", chartType)
	}
}

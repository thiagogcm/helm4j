package helm

import (
	"cmp"
	"context"
	"fmt"
	"log/slog"

	"helm.sh/helm/v4/pkg/action"
	"helm.sh/helm/v4/pkg/chart"
	"helm.sh/helm/v4/pkg/chart/loader"
)

// AnyVersion is the version constraint that matches every version, including
// pre-releases. Helm skips pre-releases when it gets no constraint.
const AnyVersion = ">0.0.0-0"

// Chart names a chart and tells how to fetch it.
type Chart struct {
	// Reference is an absolute path, an oci:// reference, the URL of an archive, or
	// the name of a chart in a repository.
	Reference string       `json:"reference"`
	Options   ChartOptions `json:"options"`
}

// ChartOptions tells how to fetch a chart.
type ChartOptions struct {
	Version string `json:"version"`
	// RepositoryURL replaces the repository that the chart reference names.
	RepositoryURL string `json:"repositoryUrl"`
	// Credentials reach only the host of RepositoryURL or, without one, the host
	// of the chart reference, unless PassCredentialsToAllHosts is set.
	Credentials               Credentials `json:"credentials"`
	PassCredentialsToAllHosts bool        `json:"passCredentialsToAllHosts"`
	TLS                       TLS         `json:"tls"`
	// IncludePreReleases makes pre-releases eligible when nothing else selects a
	// version.
	IncludePreReleases bool   `json:"includePreReleases"`
	Verify             bool   `json:"verify"`
	Keyring            string `json:"keyring"`
}

// LocateChart downloads a chart, unless it is on disk, and loads it. It returns
// its path too.
func (e *Env) LocateChart(c Chart) (string, chart.Charter, error) {
	path, err := e.fetchChart(c)
	if err != nil {
		return "", nil, fmt.Errorf("locate chart: %w", err)
	}
	loaded, err := loader.Load(path)
	if err != nil {
		return "", nil, fmt.Errorf("load chart: %w", err)
	}
	return path, loaded, nil
}

// LoadChart is like [Env.LocateChart], and makes sure that the chart holds every
// dependency that it declares. When some are missing, it downloads them if update
// is true and fails otherwise. It fails if ctx ended meanwhile, because Helm's
// downloads do not notice that.
func (e *Env) LoadChart(ctx context.Context, c Chart, update bool) (chart.Charter, error) {
	loaded, err := e.loadCompleteChart(c, update)
	return loaded, cmp.Or(err, ctx.Err())
}

func (e *Env) loadCompleteChart(c Chart, update bool) (chart.Charter, error) {
	path, loaded, err := e.LocateChart(c)
	if err != nil {
		return nil, err
	}
	accessor, err := chart.NewAccessor(loaded)
	if err != nil {
		return nil, fmt.Errorf("read chart metadata: %w", err)
	}
	if accessor.Deprecated() {
		e.Log.Warn("this chart is deprecated", slog.String("chart", c.Reference))
	}
	missing := action.CheckDependencies(loaded, accessor.MetaDependencies())
	if missing == nil {
		return loaded, nil
	}
	if !update {
		return nil, fmt.Errorf("missing chart dependencies: %w; update them, or set the option updateDependencies", missing)
	}

	if err := e.UpdateDependencies(path, DependencyOptions{}); err != nil {
		return nil, err
	}
	loaded, err = loader.Load(path)
	if err != nil {
		return nil, fmt.Errorf("reload chart after dependency update: %w", err)
	}
	return loaded, nil
}

// CheckInstallable returns an error for a chart that has no release of its
// own, such as a library chart.
func CheckInstallable(loaded chart.Charter) error {
	accessor, err := chart.NewAccessor(loaded)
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

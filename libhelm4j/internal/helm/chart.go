package helm

import (
	"cmp"
	"context"
	"fmt"
	"path"
	"strings"

	"helm.sh/helm/v4/pkg/action"
	"helm.sh/helm/v4/pkg/chart"
	"helm.sh/helm/v4/pkg/chart/loader"
	"helm.sh/helm/v4/pkg/registry"
)

// AnyVersion is the version constraint that matches every version, including
// pre-releases. Helm skips pre-releases when it gets no constraint.
const AnyVersion = ">0.0.0-0"

// Chart names a chart and tells how to fetch it.
type Chart struct {
	// Reference is a path, an oci:// reference, or the name of a chart in a
	// repository.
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

// ApplyTo copies the options for resolving the chart into options.
// IncludePreReleases becomes a version constraint, because Helm's actions ignore
// their own Devel field and leave that translation to the caller.
func (c Chart) ApplyTo(options *action.ChartPathOptions) {
	options.Version = c.versionConstraint()
	options.RepoURL = c.Options.RepositoryURL
	options.Username = c.Options.Credentials.Username
	options.Password = c.Options.Credentials.Password
	options.PassCredentialsAll = c.Options.PassCredentialsToAllHosts
	options.CertFile = c.Options.TLS.CertificateFile
	options.KeyFile = c.Options.TLS.KeyFile
	options.CaFile = c.Options.TLS.CertificateAuthorityFile
	options.InsecureSkipTLSVerify = c.Options.TLS.InsecureSkipTLSVerification
	options.PlainHTTP = c.Options.TLS.PlainHTTP
	options.Verify = c.Options.Verify
	options.Keyring = c.Options.Keyring
	if c.Options.Verify {
		options.Keyring = VerificationKeyring(c.Options.Keyring)
	}
}

// versionConstraint returns the version to request. IncludePreReleases applies
// only when neither the options nor the reference select one: Helm rejects a
// constraint that differs from the tag of an OCI reference.
func (c Chart) versionConstraint() string {
	if c.Options.Version == "" && c.Options.IncludePreReleases && !c.pinsVersion() {
		return AnyVersion
	}
	return c.Options.Version
}

// pinsVersion reports whether the chart is an OCI reference with a tag or digest.
func (c Chart) pinsVersion() bool {
	return registry.IsOCI(c.Reference) && strings.ContainsAny(path.Base(c.Reference), ":@")
}

// LocateChart downloads a chart, unless it is on disk, and loads it. It returns
// its path too.
func (e *Env) LocateChart(c Chart) (string, chart.Charter, error) {
	if err := e.ConnectChartRegistry(c); err != nil {
		return "", nil, err
	}
	// Each of Helm's actions that use charts can locate them.
	locator := action.NewInstall(e.Config)
	c.ApplyTo(&locator.ChartPathOptions)
	path, err := locator.LocateChart(c.Reference, e.Settings)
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

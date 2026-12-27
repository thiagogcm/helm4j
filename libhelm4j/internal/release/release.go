// Package release manages releases in a cluster and reads them.
package release

import (
	"cmp"
	"fmt"
	"maps"
	"strings"
	"time"

	"helm.sh/helm/v4/pkg/action"
	chartv2 "helm.sh/helm/v4/pkg/chart/v2"
	"helm.sh/helm/v4/pkg/release"
	releasev1 "helm.sh/helm/v4/pkg/release/v1"
	"helm.sh/helm/v4/pkg/storage/driver"

	"github.com/thiagogcm/libhelm4j/internal/helm"
)

// Target names a release. An empty namespace selects the one of the cluster
// settings.
type Target struct {
	Namespace string `json:"namespace"`
	Name      string `json:"name"`
}

// Summary identifies a revision of a release and tells its state.
type Summary struct {
	Name         string    `json:"name"`
	Namespace    string    `json:"namespace"`
	Revision     int       `json:"revision"`
	Status       string    `json:"status"`
	Description  string    `json:"description"`
	LastDeployed time.Time `json:"lastDeployed,omitzero"`
	ChartName    string    `json:"chartName"`
	ChartVersion string    `json:"chartVersion"`
	AppVersion   string    `json:"appVersion"`
}

// Release is a revision of a release with everything that Helm stores about it,
// except for its chart.
type Release struct {
	Summary
	FirstDeployed   time.Time         `json:"firstDeployed,omitzero"`
	Labels          map[string]string `json:"labels"`
	ServerSideApply bool              `json:"serverSideApply"`
	// Values holds what the user supplied, without the defaults of the chart.
	Values   map[string]any `json:"values"`
	Manifest string         `json:"manifest"`
	Hooks    []Hook         `json:"hooks"`
	Notes    string         `json:"notes"`
}

// Hook is a resource that Helm creates at certain events of a release.
type Hook struct {
	Name     string   `json:"name"`
	Kind     string   `json:"kind"`
	Path     string   `json:"path"`
	Manifest string   `json:"manifest"`
	Events   []string `json:"events"`
	Weight   int      `json:"weight"`
}

func summarize(rel *releasev1.Release) Summary {
	info := orZero(rel.Info)
	metadata := orZero(orZero(rel.Chart).Metadata)
	return Summary{
		Name:         rel.Name,
		Namespace:    rel.Namespace,
		Revision:     rel.Version,
		Status:       constant(info.Status),
		Description:  info.Description,
		LastDeployed: info.LastDeployed,
		ChartName:    metadata.Name,
		ChartVersion: metadata.Version,
		AppVersion:   metadata.AppVersion,
	}
}

// Of converts a release of Helm.
func Of(rel *releasev1.Release) *Release {
	info := orZero(rel.Info)
	hooks := make([]Hook, len(rel.Hooks))
	for i, hook := range rel.Hooks {
		events := make([]string, len(hook.Events))
		for j, event := range hook.Events {
			events[j] = constant(event)
		}
		hooks[i] = Hook{hook.Name, hook.Kind, hook.Path, hook.Manifest, events, hook.Weight}
	}
	return &Release{
		Summary:         summarize(rel),
		FirstDeployed:   info.FirstDeployed,
		Labels:          userLabels(rel.Labels),
		ServerSideApply: rel.ApplyMethod == string(releasev1.ApplyMethodServerSideApply),
		Values:          rel.Config,
		Manifest:        rel.Manifest,
		Hooks:           hooks,
		Notes:           info.Notes,
	}
}

// userLabels leaves out the labels that the storage of Helm adds. Helm does the
// same for a release that it reads by its revision, but not for the latest one.
func userLabels(labels map[string]string) map[string]string {
	labels = maps.Clone(labels)
	for _, name := range driver.GetSystemLabels() {
		delete(labels, name)
	}
	return labels
}

// v1 returns the only version of a release that Helm has.
func v1(rel release.Releaser) (*releasev1.Release, error) {
	if rel, ok := rel.(*releasev1.Release); ok && rel != nil {
		return rel, nil
	}
	return nil, fmt.Errorf("unsupported release type %T", rel)
}

func allV1(releases []release.Releaser) ([]*releasev1.Release, error) {
	converted := make([]*releasev1.Release, len(releases))
	for i, rel := range releases {
		var err error
		if converted[i], err = v1(rel); err != nil {
			return nil, err
		}
	}
	return converted, nil
}

// outcome converts the results of an action of Helm. Helm returns a release along
// with some errors, which shows the state that a failure left behind. A failure
// before Helm stored the release left nothing behind.
func outcome(rel release.Releaser, err error) (*Release, error) {
	result, unsupported := v1(rel)
	if unsupported != nil {
		return nil, cmp.Or(err, unsupported)
	}
	if info := orZero(result.Info); err != nil &&
		(info.Status.IsPending() || strings.HasPrefix(info.Description, "failed to render resource")) {
		return nil, err
	}
	return Of(result), err
}

// current returns the latest revision of a release.
func current(env *helm.Env, name string) (*Release, error) {
	return outcome(action.NewGet(env.Config).Run(name))
}

// orZero returns the value of a pointer, or the zero value for nil. Releases of
// other clients may lack parts.
func orZero[T chartv2.Chart | chartv2.Metadata | releasev1.Info](value *T) T {
	if value == nil {
		return *new(T)
	}
	return *value
}

// constant returns the name of the Java enum constant for a value of Helm, such
// as "pending-install".
func constant[T ~string](value T) string {
	return strings.ToUpper(strings.ReplaceAll(string(value), "-", "_"))
}

// fromConstant is the reverse of [constant].
func fromConstant[T ~string](name string) T {
	return T(strings.ToLower(strings.ReplaceAll(name, "_", "-")))
}

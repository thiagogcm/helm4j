package chart

import (
	"context"
	"fmt"

	"github.com/Masterminds/semver/v3"
	"helm.sh/helm/v4/pkg/chart/loader"
	chartv2 "helm.sh/helm/v4/pkg/chart/v2"

	"github.com/thiagogcm/libhelm4j/internal/helm"
)

// Dependency is a chart that another chart declares as a dependency.
type Dependency struct {
	Name string `json:"name"`
	// Version is a version or a range of them.
	Version    string `json:"version"`
	Repository string `json:"repository"`
	Alias      string `json:"alias"`
	// Condition is the path of a value that enables the dependency.
	Condition string   `json:"condition"`
	Tags      []string `json:"tags"`
	// Status is the name of a Java enum constant.
	Status string `json:"status"`
}

// DependencyRequest names the chart directory of [UpdateDependencies] and
// [BuildDependencies].
type DependencyRequest struct {
	Directory string                 `json:"directory"`
	Options   helm.DependencyOptions `json:"options"`
}

// UpdateDependencies downloads the latest dependencies that a chart allows, and
// writes its lock file.
func UpdateDependencies(_ context.Context, env *helm.Env, request DependencyRequest) ([]Dependency, error) {
	if err := updateDependencies(env, request.Directory, request.Options); err != nil {
		return nil, err
	}
	return readDependencies(request.Directory)
}

func updateDependencies(env *helm.Env, directory string, options helm.DependencyOptions) error {
	if err := env.ConnectRegistry(helm.RegistryOptions{TLS: options.TLS}); err != nil {
		return err
	}
	return env.UpdateDependencies(directory, options)
}

// BuildDependencies downloads the dependencies that the lock file of a chart
// names. Without a lock file, it is like [UpdateDependencies].
func BuildDependencies(_ context.Context, env *helm.Env, request DependencyRequest) ([]Dependency, error) {
	if err := env.ConnectRegistry(helm.RegistryOptions{TLS: request.Options.TLS}); err != nil {
		return nil, err
	}
	if err := env.BuildDependencies(request.Directory, request.Options); err != nil {
		return nil, err
	}
	return readDependencies(request.Directory)
}

func readDependencies(directory string) ([]Dependency, error) {
	loaded, err := loader.Load(directory)
	if err != nil {
		return nil, fmt.Errorf("load chart: %w", err)
	}
	chart, err := v2(loaded)
	if err != nil {
		return nil, err
	}
	return dependenciesOf(chart), nil
}

// dependenciesOf returns the dependencies that a chart declares, and whether it
// holds them.
func dependenciesOf(chart *chartv2.Chart) []Dependency {
	dependencies := make([]Dependency, len(chart.Metadata.Dependencies))
	for i, declared := range chart.Metadata.Dependencies {
		dependencies[i] = Dependency{
			Name:       declared.Name,
			Version:    declared.Version,
			Repository: declared.Repository,
			Alias:      declared.Alias,
			Condition:  declared.Condition,
			Tags:       declared.Tags,
			Status:     dependencyStatus(chart, declared),
		}
	}
	return dependencies
}

// dependencyStatus is a short form of the one in Helm's action, which prints it
// in a table.
func dependencyStatus(chart *chartv2.Chart, declared *chartv2.Dependency) string {
	status := "MISSING"
	for _, held := range chart.Dependencies() {
		if held.Name() != declared.Name {
			continue
		}
		if matches(held.Metadata.Version, declared.Version) {
			return "PRESENT"
		}
		status = "WRONG_VERSION"
	}
	return status
}

func matches(version, constraint string) bool {
	if version == constraint {
		return true
	}
	parsedConstraint, err := semver.NewConstraint(constraint)
	if err != nil {
		return false
	}
	parsedVersion, err := semver.NewVersion(version)
	return err == nil && parsedConstraint.Check(parsedVersion)
}

// Package chart finds, reads, checks, renders, and transfers charts.
package chart

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"

	helmchart "helm.sh/helm/v4/pkg/chart"
	"helm.sh/helm/v4/pkg/chart/common"
	chartv2 "helm.sh/helm/v4/pkg/chart/v2"
	chartutil "helm.sh/helm/v4/pkg/chart/v2/util"

	"github.com/thiagogcm/libhelm4j/internal/helm"
)

// Details is what a chart says about itself.
type Details struct {
	Metadata     Metadata     `json:"metadata"`
	Dependencies []Dependency `json:"dependencies"`
	// Values is the text of values.yaml, with its comments.
	Values                    string   `json:"values"`
	Readme                    string   `json:"readme"`
	CustomResourceDefinitions []string `json:"customResourceDefinitions"`
}

// Metadata is the content of a Chart.yaml, without the dependencies.
type Metadata struct {
	APIVersion string `json:"apiVersion"`
	Name       string `json:"name"`
	Version    string `json:"version"`
	AppVersion string `json:"appVersion"`
	// Type is the name of a Java enum constant.
	Type        string            `json:"type"`
	Description string            `json:"description"`
	KubeVersion string            `json:"kubeVersion"`
	Home        string            `json:"home"`
	Icon        string            `json:"icon"`
	Sources     []string          `json:"sources"`
	Keywords    []string          `json:"keywords"`
	Maintainers []Maintainer      `json:"maintainers"`
	Annotations map[string]string `json:"annotations"`
	Deprecated  bool              `json:"deprecated"`
}

// Maintainer is a person or an organization behind a chart.
type Maintainer struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	URL   string `json:"url"`
}

// InspectRequest names the chart of [Inspect].
type InspectRequest struct {
	Chart helm.Chart `json:"chart"`
}

// Inspect reads a chart.
func Inspect(_ context.Context, env *helm.Env, request InspectRequest) (*Details, error) {
	_, loaded, err := env.LocateChart(request.Chart)
	if err != nil {
		return nil, err
	}
	chart, err := v2(loaded)
	if err != nil {
		return nil, err
	}
	details := &Details{
		Metadata:     metadataOf(chart.Metadata),
		Dependencies: dependenciesOf(chart),
		Values:       textOf(chart.Raw, chartutil.ValuesfileName),
		Readme:       textOf(chart.Files, "readme.md", "readme.txt", "readme"),
	}
	for _, crd := range chart.CRDObjects() {
		details.CustomResourceDefinitions = append(details.CustomResourceDefinitions, string(crd.File.Data))
	}
	return details, nil
}

func metadataOf(metadata *chartv2.Metadata) Metadata {
	maintainers := make([]Maintainer, len(metadata.Maintainers))
	for i, maintainer := range metadata.Maintainers {
		maintainers[i] = Maintainer(*maintainer)
	}
	return Metadata{
		APIVersion:  metadata.APIVersion,
		Name:        metadata.Name,
		Version:     metadata.Version,
		AppVersion:  metadata.AppVersion,
		Type:        strings.ToUpper(cmp.Or(metadata.Type, "application")),
		Description: metadata.Description,
		KubeVersion: metadata.KubeVersion,
		Home:        metadata.Home,
		Icon:        metadata.Icon,
		Sources:     metadata.Sources,
		Keywords:    metadata.Keywords,
		Maintainers: maintainers,
		Annotations: metadata.Annotations,
		Deprecated:  metadata.Deprecated,
	}
}

// textOf returns the content of the first file with one of the names, which are in
// lower case.
func textOf(files []*common.File, names ...string) string {
	for _, file := range files {
		if slices.Contains(names, strings.ToLower(file.Name)) {
			return string(file.Data)
		}
	}
	return ""
}

// v2 returns the only version of a chart that Helm supports without a feature gate.
func v2(loaded helmchart.Charter) (*chartv2.Chart, error) {
	if chart, ok := loaded.(*chartv2.Chart); ok {
		return chart, nil
	}
	return nil, fmt.Errorf("unsupported chart type %T", loaded)
}

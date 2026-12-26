// Package show implements the `helm show` family of operations
// (chart, values, readme, crds, all). Each variant shares the same
// option struct, section builder, and response shape.
package show

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"helm.sh/helm/v4/pkg/action"
	"helm.sh/helm/v4/pkg/chart"
	"helm.sh/helm/v4/pkg/chart/common"
	v2chart "helm.sh/helm/v4/pkg/chart/v2"
	chartutil "helm.sh/helm/v4/pkg/chart/v2/util"
	"k8s.io/cli-runtime/pkg/printers"
	"sigs.k8s.io/yaml"

	"github.com/thiagogcm/libhelm4j/internal/helmenv"
)

// Options captures the Helm flags relevant to `helm show` and chart discovery.
type Options struct {
	Mode  action.ShowOutputFormat `json:"mode"`
	Chart string                  `json:"chart"`

	// Chart resolution (shared with install, upgrade, template, pull)
	helmenv.ChartPathOpts

	// Show-specific
	JSONPathTemplate string `json:"jsonpath,omitempty"`
}

// Sections mirrors the logical sections printed by the Helm CLI.
type Sections struct {
	Chart  string   `json:"chart,omitempty"`
	Values string   `json:"values,omitempty"`
	Readme string   `json:"readme,omitempty"`
	Crds   []string `json:"crds"`
}

// Response holds the parts of a chart that the mode selects.
type Response struct {
	ChartPath string   `json:"chartPath"`
	Sections  Sections `json:"sections"`
	CLIOutput string   `json:"cliOutput"`
}

// Run returns the parts of a chart that opts.Mode selects.
func Run(_ context.Context, env *helmenv.Env, opts Options) (Response, error) {
	if err := env.ConnectChartRegistry(opts.Chart, opts.ChartPathOpts); err != nil {
		return Response{}, err
	}

	client := action.NewShow(opts.Mode, env.Config)
	client.JSONPathTemplate = opts.JSONPathTemplate
	opts.ChartPathOpts.ApplyTo(&client.ChartPathOptions, opts.Chart)

	chartPath, ch, err := helmenv.LocateAndLoadChart(opts.Chart, env.Settings, client)
	if err != nil {
		return Response{}, err
	}
	sections, err := buildSections(client, ch)
	if err != nil {
		return Response{}, err
	}
	output, err := client.Run(chartPath)
	if err != nil {
		return Response{}, err
	}
	return Response{ChartPath: chartPath, Sections: sections, CLIOutput: output}, nil
}

func buildSections(client *action.Show, ch chart.Charter) (Sections, error) {
	sections := Sections{}

	v2ch, _ := ch.(*v2chart.Chart)

	if client.OutputFormat == action.ShowChart || client.OutputFormat == action.ShowAll {
		if v2ch != nil && v2ch.Metadata != nil {
			meta, err := yaml.Marshal(v2ch.Metadata)
			if err != nil {
				return sections, fmt.Errorf("marshal chart metadata: %w", err)
			}
			sections.Chart = string(meta)
		}
	}

	if chAcc, err := chart.NewAccessor(ch); err == nil {
		if (client.OutputFormat == action.ShowValues || client.OutputFormat == action.ShowAll) && chAcc.Values() != nil {
			if client.JSONPathTemplate != "" {
				printer, err := printers.NewJSONPathPrinter(client.JSONPathTemplate)
				if err != nil {
					return sections, fmt.Errorf("parse jsonpath: %w", err)
				}
				var buf strings.Builder
				if err := printer.Execute(&buf, chAcc.Values()); err != nil {
					return sections, fmt.Errorf("run jsonpath: %w", err)
				}
				sections.Values = buf.String()
			} else if v2ch != nil {
				// Raw files (values.yaml with comments) are only available on v2 chart.
				for _, f := range v2ch.Raw {
					if f.Name == chartutil.ValuesfileName {
						sections.Values = string(f.Data)
						break
					}
				}
			}
		}

		if client.OutputFormat == action.ShowReadme || client.OutputFormat == action.ShowAll {
			if readme := findReadmeFile(chAcc.Files()); readme != nil {
				sections.Readme = string(readme.Data)
			}
		}
	}

	if (client.OutputFormat == action.ShowCRDs || client.OutputFormat == action.ShowAll) && v2ch != nil {
		crds := v2ch.CRDObjects()
		if len(crds) > 0 {
			sections.Crds = make([]string, 0, len(crds))
			for _, crd := range crds {
				sections.Crds = append(sections.Crds, string(crd.File.Data))
			}
		}
	}

	return sections, nil
}

// readmeFileNames lists the case-insensitive filenames that count as a README
// when scanning a chart's file list.
var readmeFileNames = []string{"readme.md", "readme.txt", "readme"}

func findReadmeFile(files []*common.File) *common.File {
	for _, file := range files {
		if file == nil {
			continue
		}
		if slices.Contains(readmeFileNames, strings.ToLower(file.Name)) {
			return file
		}
	}
	return nil
}

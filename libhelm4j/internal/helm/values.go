package helm

import (
	"fmt"
	"io"
	"os"
	"strings"

	"helm.sh/helm/v4/pkg/chart/v2/loader"
)

// Values holds sources of chart values. A later source wins over an earlier one.
type Values struct {
	Sources []ValueSource `json:"sources"`
}

// ValueSource is a map of values, YAML text, or the path of a YAML file.
type ValueSource struct {
	Map  map[string]any `json:"map"`
	YAML string         `json:"yaml"`
	File string         `json:"file"`
}

// Merge merges the sources like the Helm CLI merges its value files.
func (v Values) Merge() (map[string]any, error) {
	merged := map[string]any{}
	for _, source := range v.Sources {
		values, err := source.load()
		if err != nil {
			return nil, err
		}
		merged = loader.MergeMaps(merged, values)
	}
	return merged, nil
}

func (s ValueSource) load() (map[string]any, error) {
	switch {
	case s.File != "":
		file, err := os.Open(s.File)
		if err != nil {
			return nil, fmt.Errorf("open values: %w", err)
		}
		defer file.Close()
		return parseValues(file, s.File)
	case s.YAML != "":
		return parseValues(strings.NewReader(s.YAML), "YAML text")
	default:
		return s.Map, nil
	}
}

func parseValues(reader io.Reader, name string) (map[string]any, error) {
	values, err := loader.LoadValues(reader)
	if err != nil {
		return nil, fmt.Errorf("parse values from %s: %w", name, err)
	}
	return values, nil
}

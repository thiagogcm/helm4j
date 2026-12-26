package helmenv

import (
	"testing"

	"helm.sh/helm/v4/pkg/action"
)

func TestApplyToSelectsVersion(t *testing.T) {
	const digest = "@sha256:9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08"
	tests := map[string]struct {
		chartRef string
		opts     ChartPathOpts
		want     string
	}{
		"latest stable":          {"demo/app", ChartPathOpts{}, ""},
		"latest pre-release":     {"demo/app", ChartPathOpts{Devel: true}, AnyVersion},
		"explicit version":       {"demo/app", ChartPathOpts{Version: "1.0.0", Devel: true}, "1.0.0"},
		"OCI latest pre-release": {"oci://localhost:5000/app", ChartPathOpts{Devel: true}, AnyVersion},
		"OCI tag":                {"oci://localhost:5000/app:1.0.0", ChartPathOpts{Devel: true}, ""},
		"OCI digest":             {"oci://localhost:5000/app" + digest, ChartPathOpts{Devel: true}, ""},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			var got action.ChartPathOptions
			tc.opts.ApplyTo(&got, tc.chartRef)
			if got.Version != tc.want {
				t.Errorf("version = %q, want %q", got.Version, tc.want)
			}
		})
	}
}

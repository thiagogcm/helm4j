package helm

import (
	"testing"

	"helm.sh/helm/v4/pkg/action"
)

func TestApplyToSelectsVersion(t *testing.T) {
	const digest = "@sha256:9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08"
	tests := map[string]struct {
		reference string
		options   ChartOptions
		want      string
	}{
		"latest stable":          {"demo/app", ChartOptions{}, ""},
		"latest pre-release":     {"demo/app", ChartOptions{IncludePreReleases: true}, AnyVersion},
		"explicit version":       {"demo/app", ChartOptions{Version: "1.0.0", IncludePreReleases: true}, "1.0.0"},
		"OCI latest pre-release": {"oci://localhost:5000/app", ChartOptions{IncludePreReleases: true}, AnyVersion},
		"OCI tag":                {"oci://localhost:5000/app:1.0.0", ChartOptions{IncludePreReleases: true}, ""},
		"OCI digest":             {"oci://localhost:5000/app" + digest, ChartOptions{IncludePreReleases: true}, ""},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			var got action.ChartPathOptions
			Chart{tc.reference, tc.options}.ApplyTo(&got)
			if got.Version != tc.want {
				t.Errorf("version = %q, want %q", got.Version, tc.want)
			}
		})
	}
}

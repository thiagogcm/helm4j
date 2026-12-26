package install

import (
	"encoding/json/v2"
	"regexp"
	"testing"

	"github.com/thiagogcm/libhelm4j/internal/helmtest"
)

func TestRunDerivesReleaseName(t *testing.T) {
	chart := helmtest.Chart(t, "app", nil)
	tests := map[string]struct {
		opts Options
		want string
	}{
		"generated": {Options{GenerateName: true}, `^app-\d+$`},
		"template":  {Options{NameTemplate: `{{ "DEMO" | lower }}`}, `^demo$`},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			tc.opts.DryRun = "client"
			tc.opts.Wait = "hookOnly"
			result, err := Run("", chart, tc.opts)
			if err != nil {
				t.Fatalf("install: %v", err)
			}
			var response Response
			if err := json.Unmarshal([]byte(result), &response); err != nil {
				t.Fatalf("decode response: %v", err)
			}
			if got := response.Release.Name; !regexp.MustCompile(tc.want).MatchString(got) {
				t.Errorf("release name = %q, want a match for %s", got, tc.want)
			}
		})
	}
}

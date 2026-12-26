package getrelease

import (
	"encoding/json/v2"
	"maps"
	"testing"

	"helm.sh/helm/v4/pkg/release/common"

	"github.com/thiagogcm/libhelm4j/internal/helmtest"
)

func TestRunReturnsRequestedValues(t *testing.T) {
	helmtest.UseCluster(t, "default")
	rel := helmtest.Release("demo", 1, common.StatusDeployed)
	rel.Chart.Values = map[string]any{"color": "red", "size": "small"}
	rel.Config = map[string]any{"color": "blue"}
	helmtest.Store(t, "default", rel)

	for _, mode := range []string{"all", "values"} {
		for all, want := range map[bool]map[string]any{
			false: {"color": "blue"},
			true:  {"color": "blue", "size": "small"},
		} {
			result, err := Run(mode, "demo", Options{AllValues: all})
			if err != nil {
				t.Fatalf("get %s: %v", mode, err)
			}
			var response Response
			if err := json.Unmarshal([]byte(result), &response); err != nil {
				t.Fatalf("decode response: %v", err)
			}
			if !maps.Equal(response.Values, want) {
				t.Errorf("get %s with allValues=%t = %v, want %v", mode, all, response.Values, want)
			}
		}
	}
}

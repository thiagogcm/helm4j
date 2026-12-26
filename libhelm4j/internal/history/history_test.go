package history

import (
	"slices"
	"testing"

	"helm.sh/helm/v4/pkg/release/common"

	"github.com/thiagogcm/libhelm4j/internal/helmtest"
)

func TestRunReturnsLatestRevisionsInOrder(t *testing.T) {
	helmtest.UseCluster(t, "default")
	for revision := range 11 {
		helmtest.Store(t, "default", helmtest.Release("demo", revision+1, common.StatusSuperseded))
	}

	tests := map[string]struct {
		maximum int
		want    []int
	}{
		"all":    {0, []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11}},
		"latest": {3, []int{9, 10, 11}},
		"more":   {20, []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			response, err := Run(t.Context(), helmtest.Env(), Options{Name: "demo", Max: tc.maximum})
			if err != nil {
				t.Fatalf("history: %v", err)
			}
			var got []int
			for _, entry := range response.Entries {
				got = append(got, entry.Revision)
			}
			if !slices.Equal(got, tc.want) {
				t.Errorf("revisions = %v, want %v", got, tc.want)
			}
		})
	}
}

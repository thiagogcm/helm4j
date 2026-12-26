package test

import (
	"encoding/json/v2"
	"testing"

	"helm.sh/helm/v4/pkg/release/common"
	release "helm.sh/helm/v4/pkg/release/v1"

	"github.com/thiagogcm/libhelm4j/internal/helmtest"
)

func TestRunOmitsTestsThatTheFilterLeavesOut(t *testing.T) {
	helmtest.UseCluster(t, "default")
	rel := helmtest.Release("demo", 1, common.StatusDeployed)
	rel.Hooks = []*release.Hook{{
		Name:    "smoke",
		Events:  []release.HookEvent{release.HookTest},
		LastRun: release.HookExecution{Phase: release.HookPhaseFailed},
	}}
	helmtest.Store(t, "default", rel)

	result, err := Run("demo", Options{Filter: []string{"other"}})
	if err != nil {
		t.Fatalf("test: %v", err)
	}
	var response Response
	if err := json.Unmarshal([]byte(result), &response); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(response.Results) != 0 {
		t.Errorf("results = %v, want none", response.Results)
	}
}

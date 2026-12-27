package release_test

import (
	"testing"

	"helm.sh/helm/v4/pkg/release/common"
	releasev1 "helm.sh/helm/v4/pkg/release/v1"

	"github.com/thiagogcm/libhelm4j/internal/helmtest"
	"github.com/thiagogcm/libhelm4j/internal/release"
)

func TestTestOmitsTestsThatDidNotRun(t *testing.T) {
	helmtest.UseCluster(t, "default")
	rel := helmtest.Release("demo", 1, common.StatusDeployed)
	rel.Hooks = []*releasev1.Hook{{
		Name:    "smoke",
		Events:  []releasev1.HookEvent{releasev1.HookTest},
		LastRun: releasev1.HookExecution{Phase: releasev1.HookPhaseFailed},
	}}
	helmtest.Store(t, "default", rel)

	runs, err := release.Test(t.Context(), helmtest.Env(), release.TestRequest{
		Target:  release.Target{Name: "demo"},
		Options: release.TestOptions{Only: []string{"other"}},
	})
	if err != nil {
		t.Fatalf("test: %v", err)
	}
	if len(runs) != 0 {
		t.Errorf("runs = %v, want none", runs)
	}
}

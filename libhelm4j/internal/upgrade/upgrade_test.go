package upgrade

import (
	"encoding/json/v2"
	"io"
	"testing"

	"helm.sh/helm/v4/pkg/action"
	chartcommon "helm.sh/helm/v4/pkg/chart/common"
	"helm.sh/helm/v4/pkg/chart/loader"
	kubefake "helm.sh/helm/v4/pkg/kube/fake"
	"helm.sh/helm/v4/pkg/release/common"

	"github.com/thiagogcm/libhelm4j/internal/helmenv"
	"github.com/thiagogcm/libhelm4j/internal/helmtest"
	"github.com/thiagogcm/libhelm4j/internal/releaseutil"
)

func TestInstallFallbackResolvesNamespace(t *testing.T) {
	tests := map[string]struct {
		namespace string
		want      string
	}{
		"from the current context": {"", "team-a"},
		"from the request":         {"team-b", "team-b"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			helmtest.UseCluster(t, "team-a")

			result, err := Run("demo", helmtest.Chart(t, "app", nil), Options{
				ClusterOpts: helmenv.ClusterOpts{Namespace: tc.namespace},
				Install:     true,
				DryRun:      "client",
				Wait:        "hookOnly",
			})
			if err != nil {
				t.Fatalf("upgrade: %v", err)
			}
			var response Response
			if err := json.Unmarshal([]byte(result), &response); err != nil {
				t.Fatalf("decode response: %v", err)
			}
			if got := response.Release.Namespace; got != tc.want {
				t.Errorf("namespace = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestInstallFallbackReplacesUninstalledRelease(t *testing.T) {
	helmtest.UseCluster(t, "default")
	helmtest.Store(t, "default",
		helmtest.Release("demo", 1, common.StatusSuperseded),
		helmtest.Release("demo", 2, common.StatusUninstalled),
	)
	env, err := helmenv.NewForCluster(helmenv.ClusterOpts{Namespace: "default"})
	if err != nil {
		t.Fatalf("connect to test cluster: %v", err)
	}
	env.Config.KubeClient = &kubefake.PrintingKubeClient{Out: io.Discard}
	env.Config.Capabilities = chartcommon.DefaultCapabilities.Copy()
	ch, err := loader.Load(helmtest.Chart(t, "app", nil))
	if err != nil {
		t.Fatalf("load chart: %v", err)
	}
	client := action.NewUpgrade(env.Config)
	client.Namespace = "default"
	client.WaitStrategy = "hookOnly"

	rel, err := installFallback(env, client, "demo", ch, map[string]any{}, Options{})
	if err != nil {
		t.Fatalf("install: %v", err)
	}
	if rel == nil {
		t.Fatal("expected an install, got an upgrade")
	}
	info, err := releaseutil.MapRelease(rel)
	if err != nil {
		t.Fatalf("map release: %v", err)
	}
	if info.Revision != 3 || info.Status != "deployed" {
		t.Errorf("revision %d is %s, want revision 3 to be deployed", info.Revision, info.Status)
	}
}

func TestMapUpgradeToInstallKeepsOptions(t *testing.T) {
	clientSide, serverSide := false, true
	opts := Options{
		CreateNamespace:   true,
		RollbackOnFailure: true,
		ForceReplace:      true,
		ForceConflicts:    true,
	}
	tests := map[string]struct {
		serverSideApply *bool
		want            bool
	}{
		"default":     {nil, true},
		"server-side": {&serverSide, true},
		"client-side": {&clientSide, false},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			opts.ServerSideApply = tc.serverSideApply
			client := action.NewUpgrade(&action.Configuration{})
			applyOptions(client, "demo/app", opts)
			install := action.NewInstall(&action.Configuration{})
			mapUpgradeToInstall(install, client, opts)

			if install.ServerSideApply != tc.want {
				t.Errorf("ServerSideApply = %t, want %t", install.ServerSideApply, tc.want)
			}
			if !install.CreateNamespace || !install.RollbackOnFailure || !install.ForceReplace || !install.ForceConflicts {
				t.Errorf("options were dropped: CreateNamespace=%t RollbackOnFailure=%t ForceReplace=%t ForceConflicts=%t",
					install.CreateNamespace, install.RollbackOnFailure, install.ForceReplace, install.ForceConflicts)
			}
		})
	}
}

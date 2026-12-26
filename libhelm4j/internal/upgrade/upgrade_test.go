package upgrade

import (
	"encoding/json/v2"
	"testing"

	"helm.sh/helm/v4/pkg/release/common"

	"github.com/thiagogcm/libhelm4j/internal/helmenv"
	"github.com/thiagogcm/libhelm4j/internal/helmtest"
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

	result, err := Run("demo", helmtest.Chart(t, "app", nil), Options{Install: true, Wait: "hookOnly"})
	if err != nil {
		t.Fatalf("upgrade: %v", err)
	}
	var response Response
	if err := json.Unmarshal([]byte(result), &response); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if got := response.Release; got.Revision != 3 || got.Status != "deployed" {
		t.Errorf("revision %d is %s, want revision 3 to be deployed", got.Revision, got.Status)
	}
}

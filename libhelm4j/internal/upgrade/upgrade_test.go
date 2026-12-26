package upgrade

import (
	"testing"

	"helm.sh/helm/v4/pkg/release/common"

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

			rel, err := Run(t.Context(), helmtest.Env(), Options{
				Name:      "demo",
				Chart:     helmtest.Chart(t, "app", nil),
				Namespace: tc.namespace,
				Install:   true,
				DryRun:    "client",
				Wait:      "hookOnly",
			})
			if err != nil {
				t.Fatalf("upgrade: %v", err)
			}
			if got := rel.Namespace; got != tc.want {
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

	rel, err := Run(t.Context(), helmtest.Env(), Options{Name: "demo", Chart: helmtest.Chart(t, "app", nil), Install: true, Wait: "hookOnly"})
	if err != nil {
		t.Fatalf("upgrade: %v", err)
	}
	if rel.Revision != 3 || rel.Status != "deployed" {
		t.Errorf("revision %d is %s, want revision 3 to be deployed", rel.Revision, rel.Status)
	}
}

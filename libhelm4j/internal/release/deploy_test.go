package release_test

import (
	"testing"

	"helm.sh/helm/v4/pkg/release/common"

	"github.com/thiagogcm/libhelm4j/internal/helm"
	"github.com/thiagogcm/libhelm4j/internal/helmtest"
	"github.com/thiagogcm/libhelm4j/internal/release"
)

func TestUpgradeInstallsMissingReleaseInNamespace(t *testing.T) {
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

			rel, err := release.Upgrade(t.Context(), helmtest.Env(), release.UpgradeRequest{
				Target:  release.Target{Namespace: tc.namespace, Name: "demo"},
				Chart:   helm.Chart{Reference: helmtest.Chart(t, "app", nil)},
				Options: release.UpgradeOptions{InstallIfMissing: true},
			})
			if err != nil {
				t.Fatalf("upgrade: %v", err)
			}
			if rel.Namespace != tc.want {
				t.Errorf("namespace = %q, want %q", rel.Namespace, tc.want)
			}
		})
	}
}

func TestUpgradeReplacesUninstalledRelease(t *testing.T) {
	helmtest.UseCluster(t, "default")
	helmtest.Store(t, "default",
		helmtest.Release("demo", 1, common.StatusSuperseded),
		helmtest.Release("demo", 2, common.StatusUninstalled),
	)

	rel, err := release.Upgrade(t.Context(), helmtest.Env(), release.UpgradeRequest{
		Target:  release.Target{Name: "demo"},
		Chart:   helm.Chart{Reference: helmtest.Chart(t, "app", nil)},
		Options: release.UpgradeOptions{InstallIfMissing: true},
	})
	if err != nil {
		t.Fatalf("upgrade: %v", err)
	}
	if rel.Revision != 3 || rel.Status != "DEPLOYED" {
		t.Errorf("revision %d is %s, want revision 3 to be deployed", rel.Revision, rel.Status)
	}
}

func TestInstallMergesValuesInOrder(t *testing.T) {
	helmtest.UseCluster(t, "default")
	file := t.TempDir() + "/values.yaml"
	helmtest.WriteFile(t, file, "image: {name: web, tag: v1}\nreplicas: 1\n")

	rel, err := release.Install(t.Context(), helmtest.Env(), release.InstallRequest{
		Target: release.Target{Name: "demo"},
		Chart: helm.Chart{Reference: helmtest.Chart(t, "app", map[string]string{
			"templates/NOTES.txt": "{{ .Values.image.name }}:{{ .Values.image.tag }} x{{ .Values.replicas }}",
		})},
		Options: release.InstallOptions{DeployOptions: release.DeployOptions{Values: helm.Values{Sources: []helm.ValueSource{
			{File: file},
			{YAML: "image: {tag: v2}"},
			{Map: map[string]any{"replicas": int64(10000000)}},
		}}}},
	})
	if err != nil {
		t.Fatalf("install: %v", err)
	}
	if want := "web:v2 x10000000"; rel.Notes != want {
		t.Errorf("notes = %q, want %q", rel.Notes, want)
	}
}

func TestFailureBeforeAChangeLeavesNoRelease(t *testing.T) {
	helmtest.UseCluster(t, "default")
	broken := helm.Chart{Reference: helmtest.Chart(t, "app", map[string]string{"templates/a.yaml": `{{ fail "no" }}`})}

	rel, err := release.Install(t.Context(), helmtest.Env(), release.InstallRequest{
		Target: release.Target{Name: "demo"},
		Chart:  broken,
	})
	if err == nil || rel != nil {
		t.Errorf("install = %v, %v, want only an error", rel, err)
	}
}

func TestUninstallReturnsNothingForMissingRelease(t *testing.T) {
	helmtest.UseCluster(t, "default")

	summary, err := release.Uninstall(t.Context(), helmtest.Env(), release.UninstallRequest{
		Target:  release.Target{Name: "missing"},
		Options: release.UninstallOptions{IgnoreNotFound: true},
	})
	if err != nil {
		t.Fatalf("uninstall: %v", err)
	}
	if summary != nil {
		t.Errorf("summary = %v, want none", summary)
	}
}

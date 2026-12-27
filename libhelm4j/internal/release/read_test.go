package release_test

import (
	"log/slog"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"helm.sh/helm/v4/pkg/release/common"

	"github.com/thiagogcm/libhelm4j/internal/helm"
	"github.com/thiagogcm/libhelm4j/internal/helmtest"
	"github.com/thiagogcm/libhelm4j/internal/release"
)

func TestValuesOfRelease(t *testing.T) {
	helmtest.UseCluster(t, "default")
	rel := helmtest.Release("demo", 1, common.StatusDeployed)
	rel.Chart.Values = map[string]any{"color": "red", "size": "small"}
	rel.Config = map[string]any{"color": "blue"}
	helmtest.Store(t, "default", rel)
	request := release.GetRequest{Target: release.Target{Name: "demo"}}

	stored, err := release.Get(t.Context(), helmtest.Env(), request)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if want := map[string]any{"color": "blue"}; !maps.Equal(stored.Values, want) {
		t.Errorf("values = %v, want %v", stored.Values, want)
	}
	computed, err := release.ComputedValues(t.Context(), helmtest.Env(), request)
	if err != nil {
		t.Fatalf("computed values: %v", err)
	}
	if want := map[string]any{"color": "blue", "size": "small"}; !maps.Equal(computed, want) {
		t.Errorf("computed values = %v, want %v", computed, want)
	}
}

func TestHistoryReturnsLatestRevisionsInOrder(t *testing.T) {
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
			revisions, err := release.History(t.Context(), helmtest.Env(), release.HistoryRequest{
				Target:  release.Target{Name: "demo"},
				Options: release.HistoryOptions{Max: tc.maximum},
			})
			if err != nil {
				t.Fatalf("history: %v", err)
			}
			var got []int
			for _, revision := range revisions {
				got = append(got, revision.Revision)
			}
			if !slices.Equal(got, tc.want) {
				t.Errorf("revisions = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestListSelectsReleases(t *testing.T) {
	helmtest.UseCluster(t, "team-a")
	helmtest.Store(t, "team-a",
		helmtest.Release("deployed", 1, common.StatusDeployed),
		helmtest.Release("failed", 1, common.StatusFailed),
		helmtest.Release("upgrading", 1, common.StatusPendingUpgrade),
	)
	helmtest.Store(t, "team-b", helmtest.Release("other", 1, common.StatusDeployed))
	helmtest.Store(t, helmtest.OtherContext, helmtest.Release("remote", 1, common.StatusUninstalled))

	other := helm.ClientOptions{Cluster: &helm.Cluster{Context: helmtest.OtherContext}}
	tests := map[string]struct {
		client    helm.ClientOptions
		namespace string
		options   release.ListOptions
		want      []string
	}{
		"current namespace": {want: []string{"deployed", "failed", "upgrading"}},
		"named namespace":   {namespace: "team-b", want: []string{"other"}},
		"named context":     {client: other, want: []string{"remote"}},
		"all namespaces": {
			options: release.ListOptions{AllNamespaces: true},
			want:    []string{"deployed", "failed", "other", "remote", "upgrading"},
		},
		"one status": {
			options: release.ListOptions{Status: []string{"PENDING_UPGRADE"}},
			want:    []string{"upgrading"},
		},
		"several statuses": {
			options: release.ListOptions{Status: []string{"FAILED", "DEPLOYED"}},
			want:    []string{"deployed", "failed"},
		},
		"status across all namespaces": {
			options: release.ListOptions{AllNamespaces: true, Status: []string{"DEPLOYED"}},
			want:    []string{"deployed", "other"},
		},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			assertReleases(t, tc.client, release.ListRequest{Namespace: tc.namespace, Options: tc.options}, tc.want...)
		})
	}
}

func TestListConnectsWithSettingsOfClient(t *testing.T) {
	cluster := helmtest.UseCluster(t, "team-a")
	helmtest.Store(t, "team-a", helmtest.Release("current", 1, common.StatusDeployed))
	helmtest.Store(t, helmtest.OtherContext, helmtest.Release("remote", 1, common.StatusDeployed))
	helmtest.Store(t, "default", helmtest.Release("default", 1, common.StatusDeployed))
	content := cluster.Kubeconfig("team-a")
	file := filepath.Join(t.TempDir(), "kubeconfig")
	helmtest.WriteFile(t, file, content)

	// Settings of the client must win over all of these.
	for name, value := range map[string]string{
		"KUBECONFIG":                        filepath.Join(t.TempDir(), "missing"),
		"HELM_DRIVER":                       "memory",
		"HELM_NAMESPACE":                    "team-b",
		"HELM_KUBECONTEXT":                  "missing",
		"HELM_KUBEAPISERVER":                "https://localhost:1",
		"HELM_KUBETOKEN":                    "wrong",
		"HELM_KUBECAFILE":                   "missing.pem",
		"HELM_KUBETLS_SERVER_NAME":          "wrong",
		"HELM_KUBEASUSER":                   "somebody",
		"HELM_KUBEINSECURE_SKIP_TLS_VERIFY": "true",
	} {
		t.Setenv(name, value)
	}

	tests := map[string]struct {
		cluster helm.Cluster
		want    string
	}{
		"kubeconfig file":               {helm.Cluster{Kubeconfig: file}, "current"},
		"context of kubeconfig file":    {helm.Cluster{Kubeconfig: file, Context: helmtest.OtherContext}, "remote"},
		"kubeconfig content":            {helm.Cluster{KubeconfigContent: content}, "current"},
		"context of kubeconfig content": {helm.Cluster{KubeconfigContent: content, Context: helmtest.OtherContext}, "remote"},
		"API server": {helm.Cluster{
			Server:               cluster.URL,
			Token:                cluster.Token,
			CertificateAuthority: cluster.CertificateAuthority,
		}, "default"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			client := helm.ClientOptions{Cluster: &tc.cluster, Storage: &helm.Storage{Driver: "secret"}}
			assertReleases(t, client, release.ListRequest{}, tc.want)
		})
	}
}

func TestListAcceptsSeveralKubeconfigFiles(t *testing.T) {
	helmtest.UseCluster(t, "team-a")
	helmtest.Store(t, "team-a", helmtest.Release("current", 1, common.StatusDeployed))
	files := []string{filepath.Join(t.TempDir(), "missing"), os.Getenv("KUBECONFIG")}
	t.Setenv("KUBECONFIG", strings.Join(files, string(filepath.ListSeparator)))

	assertReleases(t, helm.ClientOptions{}, release.ListRequest{}, "current")
}

func assertReleases(t *testing.T, client helm.ClientOptions, request release.ListRequest, want ...string) {
	t.Helper()
	releases, err := release.List(t.Context(), helm.New(client, slog.DiscardHandler), request)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	var got []string
	for _, rel := range releases {
		got = append(got, rel.Name)
	}
	if !slices.Equal(got, want) {
		t.Errorf("releases = %v, want %v", got, want)
	}
}

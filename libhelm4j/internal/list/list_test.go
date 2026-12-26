package list

import (
	"encoding/json/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"helm.sh/helm/v4/pkg/release/common"

	"github.com/thiagogcm/libhelm4j/internal/helmenv"
	"github.com/thiagogcm/libhelm4j/internal/helmtest"
)

func TestRunSelectsReleases(t *testing.T) {
	helmtest.UseCluster(t, "team-a")
	helmtest.Store(t, "team-a",
		helmtest.Release("deployed", 1, common.StatusDeployed),
		helmtest.Release("failed", 1, common.StatusFailed),
		helmtest.Release("upgrading", 1, common.StatusPendingUpgrade),
	)
	helmtest.Store(t, "team-b", helmtest.Release("other", 1, common.StatusDeployed))
	helmtest.Store(t, helmtest.OtherContext, helmtest.Release("remote", 1, common.StatusUninstalled))

	tests := map[string]struct {
		opts Options
		want []string
	}{
		"current namespace":           {Options{}, []string{"deployed", "failed", "upgrading"}},
		"named namespace":             {Options{ClusterOpts: helmenv.ClusterOpts{Namespace: "team-b"}}, []string{"other"}},
		"named context":               {Options{ClusterOpts: inCluster(helmenv.Cluster{Context: helmtest.OtherContext})}, []string{"remote"}},
		"all namespaces":              {Options{AllNamespaces: true}, []string{"deployed", "failed", "other", "remote", "upgrading"}},
		"one state":                   {Options{States: []string{"failed"}}, []string{"failed"}},
		"several states":              {Options{States: []string{"failed", "deployed"}}, []string{"deployed", "failed"}},
		"every pending state":         {Options{States: []string{"pending"}}, []string{"upgrading"}},
		"state across all namespaces": {Options{AllNamespaces: true, States: []string{"deployed"}}, []string{"deployed", "other"}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			assertReleases(t, tc.opts, tc.want...)
		})
	}
}

func TestRunConnectsWithTheSettingsOfTheClient(t *testing.T) {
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
		cluster helmenv.Cluster
		want    string
	}{
		"kubeconfig file":               {helmenv.Cluster{Kubeconfig: file}, "current"},
		"context of kubeconfig file":    {helmenv.Cluster{Kubeconfig: file, Context: helmtest.OtherContext}, "remote"},
		"kubeconfig content":            {helmenv.Cluster{KubeconfigContent: content}, "current"},
		"context of kubeconfig content": {helmenv.Cluster{KubeconfigContent: content, Context: helmtest.OtherContext}, "remote"},
		"API server": {helmenv.Cluster{
			Server:               cluster.URL,
			Token:                cluster.Token,
			CertificateAuthority: cluster.CertificateAuthority,
		}, "default"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			opts := inCluster(tc.cluster)
			opts.Storage = &helmenv.Storage{Driver: "secret"}
			assertReleases(t, Options{ClusterOpts: opts}, tc.want)
		})
	}
}

func TestRunAcceptsSeveralKubeconfigFiles(t *testing.T) {
	helmtest.UseCluster(t, "team-a")
	helmtest.Store(t, "team-a", helmtest.Release("current", 1, common.StatusDeployed))
	files := []string{filepath.Join(t.TempDir(), "missing"), os.Getenv("KUBECONFIG")}
	t.Setenv("KUBECONFIG", strings.Join(files, string(filepath.ListSeparator)))

	assertReleases(t, Options{}, "current")
}

func inCluster(cluster helmenv.Cluster) helmenv.ClusterOpts {
	return helmenv.ClusterOpts{ClientOpts: helmenv.ClientOpts{Cluster: &cluster}}
}

func assertReleases(t *testing.T, opts Options, want ...string) {
	t.Helper()
	result, err := Run(opts)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	var response Response
	if err := json.Unmarshal([]byte(result), &response); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	var got []string
	for _, rel := range response.Releases {
		got = append(got, rel.Name)
	}
	if !slices.Equal(got, want) {
		t.Errorf("releases = %v, want %v", got, want)
	}
}

func TestRunRejectsUnknownState(t *testing.T) {
	_, err := Run(Options{States: []string{"deployed", "running"}})
	if err == nil || !strings.Contains(err.Error(), `"running"`) {
		t.Fatalf("expected an error naming the unknown state, got %v", err)
	}
}

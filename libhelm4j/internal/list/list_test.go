package list

import (
	"encoding/json/v2"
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
		"named context":               {Options{ClusterOpts: helmenv.ClusterOpts{KubeContext: helmtest.OtherContext}}, []string{"remote"}},
		"all namespaces":              {Options{AllNamespaces: true}, []string{"deployed", "failed", "other", "remote", "upgrading"}},
		"one state":                   {Options{States: []string{"failed"}}, []string{"failed"}},
		"several states":              {Options{States: []string{"failed", "deployed"}}, []string{"deployed", "failed"}},
		"every pending state":         {Options{States: []string{"pending"}}, []string{"upgrading"}},
		"state across all namespaces": {Options{AllNamespaces: true, States: []string{"deployed"}}, []string{"deployed", "other"}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			result, err := Run(tc.opts)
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
			if !slices.Equal(got, tc.want) {
				t.Errorf("releases = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestRunRejectsUnknownContext(t *testing.T) {
	helmtest.UseCluster(t, "team-a")

	_, err := Run(Options{ClusterOpts: helmenv.ClusterOpts{KubeContext: "missing"}})
	if err == nil || !strings.Contains(err.Error(), "missing") {
		t.Fatalf("expected an error that names the context, got %v", err)
	}
}

func TestRunRejectsUnknownState(t *testing.T) {
	_, err := Run(Options{States: []string{"deployed", "running"}})
	if err == nil || !strings.Contains(err.Error(), `"running"`) {
		t.Fatalf("expected an error naming the unknown state, got %v", err)
	}
}

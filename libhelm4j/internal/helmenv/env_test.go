package helmenv

import (
	"testing"

	"helm.sh/helm/v4/pkg/kube"
)

func TestFieldManagerMatchesHelmCLI(t *testing.T) {
	if kube.ManagedFieldsManager != "helm" {
		t.Errorf("field manager = %q, want the one of the Helm CLI", kube.ManagedFieldsManager)
	}
}

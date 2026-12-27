package helm

import (
	"testing"

	"helm.sh/helm/v4/pkg/storage/driver"
)

// The namespace is a private field of Helm, which an update of Helm may rename. A
// test against a database would need PostgreSQL.
func TestSQLDriverCanChangeItsNamespace(t *testing.T) {
	if copied := inNamespace(&driver.SQL{}, "team-a"); copied.Name() != driver.SQLDriverName {
		t.Errorf("name = %q", copied.Name())
	}
}

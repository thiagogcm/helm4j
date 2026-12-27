package helm

import (
	"os"
	"path/filepath"
	"testing"

	"helm.sh/helm/v4/pkg/action"
)

func TestApplyToSelectsKeyring(t *testing.T) {
	home := t.TempDir()
	t.Setenv("GNUPGHOME", home)

	tests := []struct {
		name    string
		file    string // created before the case
		options ChartOptions
		want    string
	}{
		{"given", "", ChartOptions{Verify: true, Keyring: "keys.gpg"}, "keys.gpg"},
		{"unused", "", ChartOptions{}, ""},
		{"no keyring", "", ChartOptions{Verify: true}, filepath.Join(home, "pubring.gpg")},
		{"keybox", "pubring.kbx", ChartOptions{Verify: true}, filepath.Join(home, "pubring.kbx")},
		{"legacy keyring first", "pubring.gpg", ChartOptions{Verify: true}, filepath.Join(home, "pubring.gpg")},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if tc.file != "" {
				if err := os.WriteFile(filepath.Join(home, tc.file), nil, 0o600); err != nil {
					t.Fatalf("write keyring: %v", err)
				}
			}
			var got action.ChartPathOptions
			Chart{"demo/app", tc.options}.ApplyTo(&got)
			if got.Keyring != tc.want {
				t.Errorf("keyring = %q, want %q", got.Keyring, tc.want)
			}
		})
	}
}

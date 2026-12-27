package helm

import (
	"os"
	"path/filepath"
	"testing"
)

func TestVerificationKeyring(t *testing.T) {
	home := t.TempDir()
	t.Setenv("GNUPGHOME", home)

	tests := []struct {
		name    string
		file    string // created before the case
		keyring string
		want    string
	}{
		{"given", "", "keys.gpg", "keys.gpg"},
		{"no keyring", "", "", filepath.Join(home, "pubring.gpg")},
		{"keybox", "pubring.kbx", "", filepath.Join(home, "pubring.kbx")},
		{"legacy keyring first", "pubring.gpg", "", filepath.Join(home, "pubring.gpg")},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if tc.file != "" {
				if err := os.WriteFile(filepath.Join(home, tc.file), nil, 0o600); err != nil {
					t.Fatalf("write keyring: %v", err)
				}
			}
			if got := VerificationKeyring(tc.keyring); got != tc.want {
				t.Errorf("keyring = %q, want %q", got, tc.want)
			}
		})
	}
}

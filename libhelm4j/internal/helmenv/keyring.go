package helmenv

import (
	"os"
	"path/filepath"
)

// VerificationKeyring returns keyring, or the public keyring of GnuPG when
// keyring is empty. Helm's actions need a path, and only the Helm CLI fills in
// this default.
func VerificationKeyring(keyring string) string {
	if keyring != "" {
		return keyring
	}
	home, ok := os.LookupEnv("GNUPGHOME")
	if !ok {
		userHome, _ := os.UserHomeDir() // Without one, verification fails on the missing file.
		home = filepath.Join(userHome, ".gnupg")
	}
	legacy := filepath.Join(home, "pubring.gpg")
	keybox := filepath.Join(home, "pubring.kbx")
	if _, err := os.Stat(legacy); err != nil {
		if _, err := os.Stat(keybox); err == nil {
			return keybox
		}
	}
	return legacy
}

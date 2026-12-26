package repomgr

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gofrs/flock"
	"helm.sh/helm/v4/pkg/repo/v1"
)

const (
	lockTimeout       = 30 * time.Second
	lockRetryInterval = 20 * time.Millisecond
)

// updateRepoFile applies change to the repository configuration at path and
// saves the result, unless change fails. A lock file, shared with the Helm CLI,
// keeps concurrent updates from overwriting each other.
func updateRepoFile(path string, change func(*repo.File) error) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create repository config directory: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), lockTimeout)
	defer cancel()
	lock := flock.New(lockPath(path))
	if _, err := lock.TryLockContext(ctx, lockRetryInterval); err != nil {
		return fmt.Errorf("lock repository config: %w", err)
	}
	defer lock.Unlock() //nolint:errcheck

	repoFile, err := loadRepoFile(path)
	if err != nil {
		return err
	}
	if err := change(repoFile); err != nil {
		return err
	}
	if err := replaceRepoFile(path, repoFile); err != nil {
		return fmt.Errorf("write repository config: %w", err)
	}
	return nil
}

// lockPath returns the lock file that the Helm CLI uses for the repository
// configuration at path.
func lockPath(path string) string {
	extension := filepath.Ext(path)
	if extension == path {
		extension = ""
	}
	return strings.TrimSuffix(path, extension) + ".lock"
}

// replaceRepoFile writes the configuration to a temporary file and moves it to
// path, so that readers, which take no lock, never see a partial file.
func replaceRepoFile(path string, repoFile *repo.File) error {
	// Replace the target of a symbolic link, not the link.
	if target, err := filepath.EvalSymlinks(path); err == nil {
		path = target
	}
	temporary := path + ".tmp"
	if err := repoFile.WriteFile(temporary, 0o600); err != nil {
		return err
	}
	return os.Rename(temporary, path)
}

// loadRepoFile loads the repository configuration. A missing file is the same
// as one without repositories.
func loadRepoFile(path string) (*repo.File, error) {
	repoFile, err := repo.LoadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return repo.NewFile(), nil
	}
	if err != nil {
		return nil, fmt.Errorf("load repository config %q: %w", path, err)
	}
	return repoFile, nil
}

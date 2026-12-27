package repository

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gofrs/flock"
	"helm.sh/helm/v4/pkg/repo/v1"

	"github.com/thiagogcm/libhelm4j/internal/helm"
)

const (
	lockTimeout       = 30 * time.Second
	lockRetryInterval = 20 * time.Millisecond
)

// change applies a change to the configured repositories and saves the result,
// unless the change fails. A lock file, shared with the Helm CLI, keeps concurrent
// changes from overwriting each other.
func change(env *helm.Env, apply func(*repo.File) error) error {
	path := env.Settings.RepositoryConfig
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

	file, err := env.Repositories()
	if err != nil {
		return err
	}
	if err := apply(file); err != nil {
		return err
	}
	if err := replace(path, file); err != nil {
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

// replace writes the configuration to a temporary file and moves it to path, so
// that readers, which take no lock, never see a partial file.
func replace(path string, file *repo.File) error {
	// Replace the target of a symbolic link, not the link.
	if target, err := filepath.EvalSymlinks(path); err == nil {
		path = target
	}
	temporary := path + ".tmp"
	if err := file.WriteFile(temporary, 0o600); err != nil {
		return err
	}
	return os.Rename(temporary, path)
}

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
// unless the change fails.
func change(ctx context.Context, env *helm.Env, apply func(*repo.File) error) error {
	path := env.Settings.RepositoryConfig
	ctx, cancel := context.WithTimeout(ctx, lockTimeout)
	defer cancel()
	unlock, err := lockFile(ctx, path)
	if err != nil {
		return err
	}
	defer unlock()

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

// lockFile keeps concurrent changes of the file at path from overwriting each
// other. It waits for the lock file until ctx ends. The caller has to call unlock.
func lockFile(ctx context.Context, path string) (unlock func(), err error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, fmt.Errorf("create the directory of a configuration file: %w", err)
	}
	lock := flock.New(lockPath(path))
	if _, err := lock.TryLockContext(ctx, lockRetryInterval); err != nil {
		return nil, fmt.Errorf("lock %s: %w", path, err)
	}
	return func() { _ = lock.Unlock() }, nil
}

// lockPath returns the lock file for the configuration at path. The Helm CLI uses
// the same one for its repositories.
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

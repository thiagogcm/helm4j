package helm

import (
	"errors"
	"fmt"
	"io/fs"

	"helm.sh/helm/v4/pkg/repo/v1"
)

// ErrNoRepositories tells that an operation needs a configured repository.
var ErrNoRepositories = errors.New("no repositories configured")

// Repositories reads the configured repositories. A missing file is the same as
// one without repositories.
func (e *Env) Repositories() (*repo.File, error) {
	file, err := repo.LoadFile(e.Settings.RepositoryConfig)
	if errors.Is(err, fs.ErrNotExist) {
		return repo.NewFile(), nil
	}
	if err != nil {
		return nil, fmt.Errorf("load repository config %q: %w", e.Settings.RepositoryConfig, err)
	}
	return file, nil
}

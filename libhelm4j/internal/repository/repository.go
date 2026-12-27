// Package repository manages the chart repositories and the logins to OCI
// registries that Helm keeps in files.
package repository

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"strings"
	"sync"
	"time"

	"helm.sh/helm/v4/pkg/getter"
	"helm.sh/helm/v4/pkg/helmpath"
	"helm.sh/helm/v4/pkg/repo/v1"

	"github.com/thiagogcm/libhelm4j/internal/helm"
)

// moved holds the addresses of repositories that no longer work, and their
// successors.
var moved = map[string]string{
	"//kubernetes-charts.storage.googleapis.com":           "https://charts.helm.sh/stable",
	"//kubernetes-charts-incubator.storage.googleapis.com": "https://charts.helm.sh/incubator",
}

// Repository is a configured repository.
type Repository struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

// AddOptions holds the options of [Add].
type AddOptions struct {
	Credentials               helm.Credentials `json:"credentials"`
	PassCredentialsToAllHosts bool             `json:"passCredentialsToAllHosts"`
	TLS                       helm.TLS         `json:"tls"`
	Timeout                   helm.Timeout     `json:"timeout"`
	// Overwrite replaces a repository of the same name.
	Overwrite bool `json:"overwrite"`
}

// AddRequest names the repository of [Add].
type AddRequest struct {
	Repository
	Options AddOptions `json:"options"`
}

// Add downloads the index of a repository and saves its settings.
func Add(ctx context.Context, env *helm.Env, request AddRequest) error {
	if strings.Contains(request.Name, "/") {
		return fmt.Errorf("repository name %q must not contain '/', which separates it from the chart name in a chart reference", request.Name)
	}
	for address, successor := range moved {
		if strings.Contains(request.URL, address) {
			return fmt.Errorf("repository %q is no longer available; try %q instead", request.URL, successor)
		}
	}

	options := request.Options
	entry := &repo.Entry{
		Name:                  request.Name,
		URL:                   request.URL,
		Username:              options.Credentials.Username,
		Password:              options.Credentials.Password,
		PassCredentialsAll:    options.PassCredentialsToAllHosts,
		CertFile:              options.TLS.CertificateFile,
		KeyFile:               options.TLS.KeyFile,
		CAFile:                options.TLS.CertificateAuthorityFile,
		InsecureSkipTLSVerify: options.TLS.InsecureSkipTLSVerification,
	}
	file, err := env.Repositories()
	if err != nil {
		return err
	}
	if err := checkConflict(file, entry, options.Overwrite); err != nil {
		return err
	}
	if err := downloadIndex(env, entry, time.Duration(options.Timeout)); err != nil {
		return err
	}
	return change(ctx, env, func(file *repo.File) error {
		// Another caller may have added the name during the download.
		if err := checkConflict(file, entry, options.Overwrite); err != nil {
			return err
		}
		file.Update(entry)
		return nil
	})
}

// checkConflict returns an error if the name of entry belongs to a repository
// with other settings, unless overwrite is true.
func checkConflict(file *repo.File, entry *repo.Entry, overwrite bool) error {
	existing := file.Get(entry.Name)
	if existing == nil || overwrite || *existing == *entry {
		return nil
	}
	return fmt.Errorf("repository %q already exists with other settings", entry.Name)
}

// downloadIndex saves the index of a repository in the cache. A timeout of zero
// selects the default of Helm.
func downloadIndex(env *helm.Env, entry *repo.Entry, timeout time.Duration) error {
	timeout = cmp.Or(timeout, getter.DefaultHTTPTimeout*time.Second)
	repository, err := repo.NewChartRepository(entry, env.Getters(getter.WithTimeout(timeout)))
	if err != nil {
		return err
	}
	repository.CachePath = env.Settings.RepositoryCache
	_, err = repository.DownloadIndexFile()
	return err
}

// ListRequest is empty.
type ListRequest struct{}

// List returns the configured repositories.
func List(_ context.Context, env *helm.Env, _ ListRequest) ([]Repository, error) {
	file, err := env.Repositories()
	if err != nil {
		return nil, err
	}
	repositories := make([]Repository, len(file.Repositories))
	for i, entry := range file.Repositories {
		repositories[i] = Repository{entry.Name, entry.URL}
	}
	return repositories, nil
}

// UpdateRequest names the repositories of [Update]. Without a name, it updates
// all of them.
type UpdateRequest struct {
	Names []string `json:"names"`
}

// Updated is the outcome of [Update] for a repository.
type Updated struct {
	Name string `json:"name"`
	// Failure tells why the download failed.
	Failure string `json:"failure,omitzero"`
}

// Update downloads the current indexes of repositories. A failed download is a
// result, not an error.
func Update(_ context.Context, env *helm.Env, request UpdateRequest) ([]Updated, error) {
	file, err := env.Repositories()
	if err != nil {
		return nil, err
	}
	if len(file.Repositories) == 0 {
		return nil, helm.ErrNoRepositories
	}
	entries := file.Repositories
	if len(request.Names) > 0 {
		entries = make([]*repo.Entry, len(request.Names))
		for i, name := range request.Names {
			if entries[i] = file.Get(name); entries[i] == nil {
				return nil, notFound(name)
			}
		}
	}

	results := make([]Updated, len(entries))
	var downloads sync.WaitGroup
	for i, entry := range entries {
		downloads.Go(func() {
			results[i].Name = entry.Name
			if err := downloadIndex(env, entry, 0); err != nil {
				results[i].Failure = err.Error()
			}
		})
	}
	downloads.Wait()
	return results, nil
}

// RemoveRequest names the repositories of [Remove].
type RemoveRequest struct {
	Names []string `json:"names"`
}

// Remove forgets repositories and deletes their cached indexes. It changes
// nothing if one of them does not exist.
func Remove(ctx context.Context, env *helm.Env, request RemoveRequest) error {
	if err := change(ctx, env, func(file *repo.File) error {
		for _, name := range request.Names {
			if !file.Remove(name) {
				return notFound(name)
			}
		}
		return nil
	}); err != nil {
		return err
	}
	for _, name := range request.Names {
		removeIndex(env, name)
	}
	return nil
}

func notFound(name string) error {
	return fmt.Errorf("repository %q not found", name)
}

// removeIndex deletes the cached files of a repository. The root keeps a name
// such as "../other" from reaching files outside of the cache.
func removeIndex(env *helm.Env, name string) {
	cache, err := os.OpenRoot(env.Settings.RepositoryCache)
	if err != nil {
		env.Log.Warn("open the repository cache", slog.Any("error", err))
		return
	}
	defer cache.Close()
	for _, file := range []string{helmpath.CacheIndexFile(name), helmpath.CacheChartsFile(name)} {
		if err := cache.Remove(file); err != nil && !errors.Is(err, fs.ErrNotExist) {
			env.Log.Warn("remove a cached index", slog.Any("error", err))
		}
	}
}

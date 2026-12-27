package chart

import (
	"cmp"
	"context"
	"fmt"
	"log/slog"
	"path/filepath"
	"strings"

	"github.com/Masterminds/semver/v3"
	"helm.sh/helm/v4/pkg/cmd/search"
	"helm.sh/helm/v4/pkg/helmpath"
	"helm.sh/helm/v4/pkg/repo/v1"

	"github.com/thiagogcm/libhelm4j/internal/helm"
)

const (
	// maxScore is the limit of the Helm CLI. A lower score is a better match.
	maxScore      = 25
	latestVersion = ">0.0.0"
)

// Summary is a version of a chart that a search found.
type Summary struct {
	// Name includes the name of a configured repository, such as "bitnami/nginx".
	Name           string `json:"name"`
	Version        string `json:"version"`
	AppVersion     string `json:"appVersion"`
	Description    string `json:"description"`
	RepositoryName string `json:"repositoryName"`
	RepositoryURL  string `json:"repositoryUrl"`
	// HubURL is the page of the chart on a hub.
	HubURL string `json:"hubUrl"`
}

// RepositorySearchOptions holds the options of [SearchRepositories].
type RepositorySearchOptions struct {
	RegularExpression  bool   `json:"regularExpression"`
	AllVersions        bool   `json:"allVersions"`
	IncludePreReleases bool   `json:"includePreReleases"`
	Version            string `json:"version"`
}

// RepositorySearchRequest holds the keyword of [SearchRepositories]. An empty one
// matches every chart.
type RepositorySearchRequest struct {
	Keyword string                  `json:"keyword"`
	Options RepositorySearchOptions `json:"options"`
}

// SearchRepositories searches the cached indexes of the configured repositories.
// The best match comes first.
func SearchRepositories(_ context.Context, env *helm.Env, request RepositorySearchRequest) ([]Summary, error) {
	options := request.Options
	expression := options.Version
	if expression == "" && options.IncludePreReleases {
		expression = helm.AnyVersion
	}
	constraint, err := semver.NewConstraint(cmp.Or(expression, latestVersion))
	if err != nil {
		return nil, fmt.Errorf("parse version %q: %w", options.Version, err)
	}

	index, urls, err := loadIndex(env)
	if err != nil {
		return nil, err
	}
	found := index.All()
	if request.Keyword != "" {
		if found, err = index.Search(request.Keyword, maxScore, options.RegularExpression); err != nil {
			return nil, fmt.Errorf("search repositories: %w", err)
		}
	}
	search.SortScore(found) // The latest version of each chart comes first.

	var summaries []Summary
	seen := map[string]bool{}
	for _, result := range found {
		version, err := semver.NewVersion(result.Chart.Version)
		if err != nil || !constraint.Check(version) || seen[result.Name] && !options.AllVersions {
			continue
		}
		seen[result.Name] = true
		repository, _, _ := strings.Cut(result.Name, "/")
		summaries = append(summaries, Summary{
			Name:           result.Name,
			Version:        result.Chart.Version,
			AppVersion:     result.Chart.AppVersion,
			Description:    result.Chart.Description,
			RepositoryName: repository,
			RepositoryURL:  urls[repository],
		})
	}
	return summaries, nil
}

// loadIndex loads the cached indexes of the configured repositories. It also
// returns the address of each repository by its name.
func loadIndex(env *helm.Env) (*search.Index, map[string]string, error) {
	configured, err := env.Repositories()
	if err != nil {
		return nil, nil, err
	}
	if len(configured.Repositories) == 0 {
		return nil, nil, helm.ErrNoRepositories
	}
	index := search.NewIndex()
	urls := map[string]string{}
	for _, repository := range configured.Repositories {
		urls[repository.Name] = repository.URL
		charts, err := repo.LoadIndexFile(
			filepath.Join(env.Settings.RepositoryCache, helmpath.CacheIndexFile(repository.Name)))
		if err != nil {
			env.Log.Warn("skip a repository without a usable index; update the repositories",
				slog.String("repository", repository.Name), slog.Any("error", err))
			continue
		}
		// Index every version, so that a chart whose newest version does not
		// match the constraint is still found by an older one.
		index.AddRepo(repository.Name, charts, true)
	}
	return index, urls, nil
}

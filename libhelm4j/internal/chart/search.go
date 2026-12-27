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

	index, urls, err := loadIndex(env, constraint, options.AllVersions)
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

	summaries := make([]Summary, len(found))
	for i, result := range found {
		repository, _, _ := strings.Cut(result.Name, "/")
		summaries[i] = Summary{
			Name:           result.Name,
			Version:        result.Chart.Version,
			AppVersion:     result.Chart.AppVersion,
			Description:    result.Chart.Description,
			RepositoryName: repository,
			RepositoryURL:  urls[repository],
		}
	}
	return summaries, nil
}

// loadIndex loads the versions that match constraint from the cached indexes of the
// configured repositories: the latest one of each chart, or all of them. It also
// returns the address of each repository by its name.
func loadIndex(env *helm.Env, constraint *semver.Constraints, allVersions bool) (*search.Index, map[string]string, error) {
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
		// The search is slow for many versions, so it gets only those that count.
		for name, versions := range charts.Entries {
			charts.Entries[name] = selectVersions(versions, constraint, allVersions)
		}
		index.AddRepo(repository.Name, charts, true)
	}
	return index, urls, nil
}

// selectVersions returns the versions that match constraint, or only the first one.
// The latest version comes first in an index.
func selectVersions(versions repo.ChartVersions, constraint *semver.Constraints, all bool) repo.ChartVersions {
	var selected repo.ChartVersions
	for _, candidate := range versions {
		version, err := semver.NewVersion(candidate.Version)
		if err != nil || !constraint.Check(version) {
			continue
		}
		selected = append(selected, candidate)
		if !all {
			break
		}
	}
	return selected
}

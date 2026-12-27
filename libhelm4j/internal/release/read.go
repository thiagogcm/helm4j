package release

import (
	"cmp"
	"context"
	"slices"

	"helm.sh/helm/v4/pkg/action"
	releasev1 "helm.sh/helm/v4/pkg/release/v1"

	"github.com/thiagogcm/libhelm4j/internal/helm"
)

// GetOptions selects a revision. Zero selects the latest one.
type GetOptions struct {
	Revision int `json:"revision"`
}

// GetRequest names the release of [Get] and [ComputedValues].
type GetRequest struct {
	Target
	Options GetOptions `json:"options"`
}

// Get returns a revision of a release.
func Get(ctx context.Context, env *helm.Env, request GetRequest) (*Release, error) {
	if err := env.Connect(ctx, request.Namespace); err != nil {
		return nil, err
	}
	client := action.NewGet(env.Config)
	client.Version = request.Options.Revision
	return outcome(client.Run(request.Name))
}

// ComputedValues returns the values of a revision merged into the defaults of its
// chart.
func ComputedValues(ctx context.Context, env *helm.Env, request GetRequest) (map[string]any, error) {
	if err := env.Connect(ctx, request.Namespace); err != nil {
		return nil, err
	}
	client := action.NewGetValues(env.Config)
	client.Version = request.Options.Revision
	client.AllValues = true
	return client.Run(request.Name)
}

// HistoryOptions limits the result to the latest revisions. Zero returns all of
// them.
type HistoryOptions struct {
	Max int `json:"max"`
}

// HistoryRequest names the release of [History].
type HistoryRequest struct {
	Target
	Options HistoryOptions `json:"options"`
}

// History returns the revisions of a release, oldest first.
func History(ctx context.Context, env *helm.Env, request HistoryRequest) ([]Summary, error) {
	if err := env.Connect(ctx, request.Namespace); err != nil {
		return nil, err
	}
	revisions, err := history(env, request.Name)
	if err != nil {
		return nil, err
	}
	if limit := request.Options.Max; limit > 0 && len(revisions) > limit {
		revisions = revisions[len(revisions)-limit:]
	}
	return summarizeAll(revisions), nil
}

// history returns every revision of a release, oldest first. Helm's own action
// returns them in the order of the storage backend.
func history(env *helm.Env, name string) ([]*releasev1.Release, error) {
	revisions, err := action.NewHistory(env.Config).Run(name)
	if err != nil {
		return nil, err
	}
	releases, err := allV1(revisions)
	slices.SortFunc(releases, func(a, b *releasev1.Release) int { return cmp.Compare(a.Version, b.Version) })
	return releases, err
}

// ListOptions selects and orders releases.
type ListOptions struct {
	AllNamespaces bool `json:"allNamespaces"`
	// Filter is a regular expression for names.
	Filter string `json:"filter"`
	// Status holds names of Java enum constants. Empty selects every status.
	Status []string `json:"status"`
	// Selector is a Kubernetes label selector.
	Selector   string `json:"selector"`
	Limit      int    `json:"limit"`
	Offset     int    `json:"offset"`
	SortByDate bool   `json:"sortByDate"`
	Reverse    bool   `json:"reverse"`
}

// ListRequest names the namespace of [List].
type ListRequest struct {
	Namespace string      `json:"namespace"`
	Options   ListOptions `json:"options"`
}

// List returns the latest revision of each release that the options select.
func List(ctx context.Context, env *helm.Env, request ListRequest) ([]Summary, error) {
	options := request.Options
	var err error
	if options.AllNamespaces {
		err = env.ConnectAllNamespaces(ctx)
	} else {
		err = env.Connect(ctx, request.Namespace)
	}
	if err != nil {
		return nil, err
	}

	client := action.NewList(env.Config)
	client.AllNamespaces = options.AllNamespaces
	client.Filter = options.Filter
	client.Selector = options.Selector
	client.Limit = options.Limit
	client.Offset = options.Offset
	client.ByDate = options.SortByDate
	client.SortReverse = options.Reverse
	if len(options.Status) > 0 {
		client.StateMask = 0
		for _, status := range options.Status {
			client.StateMask |= client.StateMask.FromName(fromConstant[string](status))
		}
	}
	found, err := client.Run()
	if err != nil {
		return nil, err
	}
	releases, err := allV1(found)
	return summarizeAll(releases), err
}

func summarizeAll(releases []*releasev1.Release) []Summary {
	summaries := make([]Summary, len(releases))
	for i, rel := range releases {
		summaries[i] = summarize(rel)
	}
	return summaries
}

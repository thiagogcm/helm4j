package release

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"helm.sh/helm/v4/pkg/action"
	releasev1 "helm.sh/helm/v4/pkg/release/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/thiagogcm/libhelm4j/internal/helm"
)

// TestOptions holds the options of [Test].
type TestOptions struct {
	Timeout helm.Timeout `json:"timeout"`
	// Only selects tests by name. Empty selects all of them.
	Only []string `json:"only"`
}

// TestRequest names the release of [Test].
type TestRequest struct {
	Target
	Options TestOptions `json:"options"`
}

// TestRun is the outcome of one test of a release.
type TestRun struct {
	Name        string    `json:"name"`
	Status      string    `json:"status"`
	StartedAt   time.Time `json:"startedAt"`
	CompletedAt time.Time `json:"completedAt"`
}

// Test runs the tests of a release, which end at the first one that fails. A
// failed test is a result and not an error.
func Test(ctx context.Context, env *helm.Env, request TestRequest) ([]TestRun, error) {
	if err := env.Connect(ctx, request.Namespace); err != nil {
		return nil, err
	}
	client := action.NewReleaseTesting(env.Config)
	client.Namespace = env.Namespace
	client.Timeout = request.Options.Timeout.OrDefault()
	client.WaitOptions = helm.WaitOptions()
	if len(request.Options.Only) > 0 {
		client.Filters[action.IncludeNameFilter] = request.Options.Only
	}

	start := time.Now()
	tested, cleanUp, err := client.Run(request.Name)
	defer cleanUp() //nolint:errcheck // Helm logs what it could not delete.
	rel, _ := tested.(*releasev1.Release)
	if rel == nil {
		return nil, err
	}

	// The release also holds the tests that did not run, with the outcome of an
	// earlier run.
	var runs []TestRun
	failed := false
	for _, hook := range rel.Hooks {
		run := hook.LastRun
		if !slices.Contains(hook.Events, releasev1.HookTest) || run.StartedAt.Before(start) {
			continue
		}
		failed = failed || run.Phase == releasev1.HookPhaseFailed
		runs = append(runs, TestRun{hook.Name, strings.ToUpper(string(run.Phase)), run.StartedAt, run.CompletedAt})
	}
	if err != nil && (!failed || !isTestFailure(ctx, err)) {
		return nil, err
	}
	return runs, nil
}

// isTestFailure tells a test that failed from one that could not run to its end.
func isTestFailure(ctx context.Context, err error) bool {
	rejected := apierrors.ReasonForError(err) != metav1.StatusReasonUnknown
	return ctx.Err() == nil && !errors.Is(err, context.DeadlineExceeded) && !rejected
}

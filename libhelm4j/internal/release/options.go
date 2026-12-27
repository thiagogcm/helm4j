package release

import (
	"helm.sh/helm/v4/pkg/action"
	"helm.sh/helm/v4/pkg/kube"
)

// The types below hold names of Java enum constants, or nothing for the default.

// DryRun selects how to simulate an operation.
type DryRun string

func (d DryRun) strategy() action.DryRunStrategy {
	if d == "" {
		return action.DryRunNone
	}
	return fromConstant[action.DryRunStrategy](string(d))
}

// WaitMode selects what an operation waits for.
type WaitMode string

// strategy returns the strategy of Helm, whose actions have no default.
func (w WaitMode) strategy() kube.WaitStrategy {
	switch w {
	case "HOOK_ONLY":
		return kube.HookOnlyStrategy
	case "LEGACY":
		return kube.LegacyStrategy
	default:
		return kube.StatusWatcherStrategy
	}
}

// ApplyStrategy selects how changes reach the resources of a release.
type ApplyStrategy string

const (
	serverSide               ApplyStrategy = "SERVER_SIDE"
	serverSideForceConflicts ApplyStrategy = "SERVER_SIDE_FORCE_CONFLICTS"
	clientSide               ApplyStrategy = "CLIENT_SIDE"
	clientSideReplace        ApplyStrategy = "CLIENT_SIDE_REPLACE"
)

// serverSideApply returns the setting for a release that exists. Without a
// strategy, the release keeps its earlier one.
func (s ApplyStrategy) serverSideApply() string {
	switch s {
	case serverSide, serverSideForceConflicts:
		return "true"
	case clientSide, clientSideReplace:
		return "false"
	default:
		return "auto"
	}
}

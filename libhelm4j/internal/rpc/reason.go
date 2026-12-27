package rpc

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"helm.sh/helm/v4/pkg/storage/driver"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"oras.land/oras-go/v2/registry/remote/auth"
	"oras.land/oras-go/v2/registry/remote/errcode"
)

// Reason tells Java why an operation failed. The values are the names of its
// HelmException.Reason constants.
type Reason string

const (
	ReleaseNotFound     Reason = "RELEASE_NOT_FOUND"
	ReleaseExists       Reason = "RELEASE_EXISTS"
	OperationInProgress Reason = "OPERATION_IN_PROGRESS"
	Timeout             Reason = "TIMEOUT"
	Cancelled           Reason = "CANCELLED"
	ClusterUnreachable  Reason = "CLUSTER_UNREACHABLE"
	AccessDenied        Reason = "ACCESS_DENIED"
	Other               Reason = "OTHER"
)

// messages holds texts that Helm uses for failures that it exports no error
// value for. The cluster tests of the Java client cover them.
var messages = map[string]Reason{
	"cannot reuse a name that is still in use":                    ReleaseExists,
	"another operation (install/upgrade/rollback) is in progress": OperationInProgress,
	"kubernetes cluster unreachable":                              ClusterUnreachable,
	"release has no ":                                             ReleaseNotFound, // A rollback to a missing revision.
	" : 401 Unauthorized":                                         AccessDenied,
	" : 403 Forbidden":                                            AccessDenied,
}

// reasonOf classifies the error of a call with context ctx.
func reasonOf(ctx context.Context, err error) Reason {
	switch {
	case ctx.Err() != nil:
		return Cancelled
	case apierrors.IsForbidden(err), apierrors.IsUnauthorized(err), errors.Is(err, auth.ErrBasicCredentialNotFound):
		return AccessDenied
	case errors.Is(err, driver.ErrReleaseNotFound), errors.Is(err, driver.ErrNoDeployedReleases):
		return ReleaseNotFound
	case errors.Is(err, driver.ErrReleaseExists):
		// Another client stored the same revision first.
		return OperationInProgress
	}
	if response, ok := errors.AsType[*errcode.ErrorResponse](err); ok &&
		(response.StatusCode == http.StatusUnauthorized || response.StatusCode == http.StatusForbidden) {
		return AccessDenied
	}
	for message, reason := range messages {
		if strings.Contains(err.Error(), message) {
			return reason
		}
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return Timeout
	}
	return Other
}

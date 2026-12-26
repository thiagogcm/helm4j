// Package bridge provides the pure-Go side of the CGo boundary: JSON
// marshalling, option parsing, and structured error encoding.
//
// All functions in this package work exclusively with Go strings — the thin
// CGo conversion layer (goString / toCString / FreeString) lives in main.go.
// This design keeps the package fully testable without a CGo toolchain.
package bridge

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"helm.sh/helm/v4/pkg/kube"

	"github.com/thiagogcm/libhelm4j/internal/helmlog"
)

// Pipeline stages reported in error payloads.
const (
	StageParseOptions = "parseOptions"
	StageRun          = "runOperation"
	StageMarshal      = "marshalResponse"
	StagePanic        = "panic"
	StageMarshalError = "marshalError"
)

// OperationError is a structured error payload returned across the FFM
// boundary. It carries an error message, the pipeline stage that failed,
// and an optional Context map for operation-specific metadata (e.g. mode,
// chartRef for show errors). Context entries appear next to the stage and
// error members, the flat shape that the Java gateway decodes.
type OperationError struct {
	Stage   string            `json:"stage,omitempty"`
	Error   string            `json:"error"`
	Context map[string]string `json:",embed"`
}

// EncodeError serialises an OperationError as a JSON string. The optional
// kvPairs argument accepts alternating key/value strings that are promoted
// to top-level JSON fields (e.g. "mode", "chart", "chartRef", "myChart").
// If marshalling itself fails, a hand-crafted fallback JSON is returned so
// the caller always gets a valid payload.
func EncodeError(stage string, err error, kvPairs ...string) string {
	var ctx map[string]string
	if n := len(kvPairs); n >= 2 {
		ctx = make(map[string]string, n/2)
		for i := 0; i+1 < n; i += 2 {
			ctx[kvPairs[i]] = kvPairs[i+1]
		}
	}

	payload, marshalErr := MarshalJSON(OperationError{
		Stage:   stage,
		Error:   err.Error(),
		Context: ctx,
	})
	if marshalErr != nil {
		helmlog.Logger().Error(
			"failed to encode error payload",
			slog.String("stage", stage),
			slog.Any("error", marshalErr),
		)
		return `{"error":"failed to encode error payload","stage":"` + StageMarshalError + `"}`
	}
	return payload
}

// ValidateWaitStrategy returns an error when the supplied wire value is not
// one of the accepted Helm v4 kube wait strategies. Empty input is valid
// (Helm picks the default). Strategy names are sourced from kube.WaitStrategy
// constants so an upstream rename is caught at compile time.
func ValidateWaitStrategy(value string) error {
	switch kube.WaitStrategy(value) {
	case "", kube.StatusWatcherStrategy, kube.LegacyStrategy, kube.HookOnlyStrategy:
		return nil
	default:
		return fmt.Errorf("invalid wait strategy %q: must be one of %q, %q, %q",
			value, kube.StatusWatcherStrategy, kube.LegacyStrategy, kube.HookOnlyStrategy)
	}
}

// DefaultTimeout bounds each wait for Kubernetes when a request sets no
// timeout. It is the default of the Helm CLI. Helm's actions have none.
const DefaultTimeout = 5 * time.Minute

// ParseTimeout decodes the timeout option of a release operation. Empty input
// yields [DefaultTimeout].
func ParseTimeout(value string) (time.Duration, error) {
	if value == "" {
		return DefaultTimeout, nil
	}
	timeout, err := time.ParseDuration(value)
	if err != nil {
		return 0, fmt.Errorf("invalid timeout %q: %w", value, err)
	}
	return timeout, nil
}

// parseOptions rejects members that the target options type does not declare,
// so a mismatch between the Java and Go sides fails instead of dropping an
// option.
var parseOptions = json.JoinOptions(
	json.RejectUnknownMembers(true),
	json.WithUnmarshalers(json.UnmarshalFromFunc(unmarshalInteger)),
)

// unmarshalInteger decodes integers held in an untyped value, such as a chart
// value, as int64. The default float64 loses precision and makes templates
// render 10000000 as 1e+07.
func unmarshalInteger(dec *jsontext.Decoder, target *any) error {
	if dec.PeekKind() != jsontext.KindNumber {
		return errors.ErrUnsupported
	}
	token, err := dec.ReadToken()
	if err != nil {
		return err
	}
	if integer, err := token.Int(); err == nil {
		*target = integer
		return nil
	}
	*target, err = token.Float()
	return err
}

// ParseOptions unmarshals a JSON string into the target options type T.
// An empty or whitespace-only input returns the zero value of T (no error).
func ParseOptions[T any](raw string) (T, error) {
	var opts T
	if strings.TrimSpace(raw) == "" {
		return opts, nil
	}
	if err := json.Unmarshal([]byte(raw), &opts, parseOptions); err != nil {
		return opts, fmt.Errorf("decode options: %w", err)
	}
	return opts, nil
}

// MarshalJSON serialises any value to a JSON string. Invalid UTF-8, which chart
// files may contain, is replaced rather than rejected.
func MarshalJSON(value any) (string, error) {
	b, err := json.Marshal(value, jsontext.AllowInvalidUTF8(true))
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// Run is the canonical operation pipeline: parse JSON options into T, invoke
// op, and return either the JSON result string or an encoded error payload.
// kvPairs are promoted to top-level fields in error payloads as context.
//
// The returned string is always a valid JSON document — either the operation's
// own response or an OperationError envelope produced by EncodeError.
func Run[T any](raw string, op func(T) (string, error), kvPairs ...string) string {
	opts, err := ParseOptions[T](raw)
	if err != nil {
		return EncodeError(StageParseOptions, err, kvPairs...)
	}
	result, err := op(opts)
	if err != nil {
		return EncodeError(StageRun, err, kvPairs...)
	}
	return result
}

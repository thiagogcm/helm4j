// Package rpc runs Helm operations that Java requests by name, with JSON for the
// request and the response. It works with Go strings, so that tests do not need
// cgo.
package rpc

import (
	"context"
	"encoding/json/jsontext"
	"fmt"
	"log/slog"
	"runtime/debug"
	"sync"

	"github.com/thiagogcm/libhelm4j/internal/helmenv"
	"github.com/thiagogcm/libhelm4j/internal/releaseutil"
)

// Operation runs a Helm operation with its JSON options.
type Operation func(ctx context.Context, env *helmenv.Env, options jsontext.Value) (any, error)

// Bind returns the [Operation] that decodes its options for run. A run that fails
// may return a [releaseutil.ReleaseInfo] too, which Java receives as the release
// that the failure left behind.
func Bind[Q, R any](run func(context.Context, *helmenv.Env, Q) (R, error)) Operation {
	return func(ctx context.Context, env *helmenv.Env, options jsontext.Value) (any, error) {
		var request Q
		if err := decode(options, &request); err != nil {
			return nil, fmt.Errorf("decode options: %w", err)
		}
		return run(ctx, env, request)
	}
}

// Server runs the operations of a table.
type Server struct {
	operations map[string]Operation
	// running holds the [context.CancelFunc] of each call by its number.
	running sync.Map
}

// NewServer returns a server for operations, by name.
func NewServer(operations map[string]Operation) *Server {
	return &Server{operations: operations}
}

type request struct {
	Client helmenv.ClientOpts `json:"client"`
	// Debug asks for every log line. Otherwise only warnings are returned.
	Debug   bool           `json:"debug"`
	Options jsontext.Value `json:"options"`
}

type response struct {
	Result  any      `json:"result,omitzero"`
	Failure *failure `json:"failure,omitzero"`
	Log     []line   `json:"log,omitzero"`
}

type failure struct {
	Reason  Reason `json:"reason"`
	Message string `json:"message"`
	// Release is the state that the failure left behind.
	Release *releaseutil.ReleaseInfo `json:"release,omitzero"`
}

// Call runs the named operation and returns its response. [Server.Cancel] with
// the same number ends the call early.
func (s *Server) Call(number int64, operation, document string) string {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	s.running.Store(number, cancel)
	defer s.running.Delete(number)

	log := &recorder{}
	result, err := s.run(ctx, log, operation, document)
	answer := response{Result: result, Log: log.recorded()}
	if err != nil {
		release, _ := result.(*releaseutil.ReleaseInfo)
		answer.Result = nil
		answer.Failure = &failure{Reason: reasonOf(ctx, err), Message: err.Error(), Release: release}
	}
	encoded, err := encode(answer)
	if err != nil {
		return `{"failure":{"reason":"OTHER","message":"encode the response of Helm"}}`
	}
	return string(encoded)
}

// Cancel ends the waits of a running call. It has no effect on a call that is
// unknown or has ended.
func (s *Server) Cancel(number int64) {
	if cancel, ok := s.running.Load(number); ok {
		cancel.(context.CancelFunc)()
	}
}

func (s *Server) run(ctx context.Context, log *recorder, operation, document string) (result any, err error) {
	// A panic that leaves an exported function ends the Java process.
	defer func() {
		if recovered := recover(); recovered != nil {
			slog.New(log).Error("panic", slog.Any("value", recovered), slog.String("stack", string(debug.Stack())))
			result, err = nil, fmt.Errorf("panic in %s: %v", operation, recovered)
		}
	}()
	run, ok := s.operations[operation]
	if !ok {
		return nil, fmt.Errorf("unknown operation %q", operation)
	}
	var request request
	if err := decode([]byte(document), &request); err != nil {
		return nil, fmt.Errorf("decode request: %w", err)
	}
	if request.Debug {
		log.level = slog.LevelDebug
	} else {
		log.level = slog.LevelWarn
	}
	return run(ctx, helmenv.New(request.Client, log), request.Options)
}

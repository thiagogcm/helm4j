package rpc

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"sync"
)

// line is a log line of an operation. Java passes it on to its own logger.
type line struct {
	Level   string `json:"level"`
	Message string `json:"message"`
}

// recorder is a [slog.Handler] that keeps the lines of one call.
type recorder struct {
	level slog.Level
	mu    sync.Mutex
	lines []line
}

func (r *recorder) Enabled(_ context.Context, level slog.Level) bool { return level >= r.level }

func (r *recorder) Handle(ctx context.Context, record slog.Record) error {
	return withAttrs{r, nil}.Handle(ctx, record)
}

func (r *recorder) WithAttrs(attrs []slog.Attr) slog.Handler { return withAttrs{r, attrs} }

func (r *recorder) WithGroup(string) slog.Handler { return r }

func (r *recorder) recorded() []line {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.lines)
}

// withAttrs adds attributes to each line of a [recorder].
type withAttrs struct {
	*recorder
	attrs []slog.Attr
}

func (h withAttrs) Handle(_ context.Context, record slog.Record) error {
	var message strings.Builder
	message.WriteString(record.Message)
	add := func(attr slog.Attr) bool {
		fmt.Fprintf(&message, " %s=%v", attr.Key, attr.Value)
		return true
	}
	for _, attr := range h.attrs {
		add(attr)
	}
	record.Attrs(add)

	h.mu.Lock()
	defer h.mu.Unlock()
	h.lines = append(h.lines, line{Level: record.Level.String(), Message: message.String()})
	return nil
}

func (h withAttrs) WithAttrs(attrs []slog.Attr) slog.Handler {
	return withAttrs{h.recorder, slices.Concat(h.attrs, attrs)}
}

func (h withAttrs) WithGroup(string) slog.Handler { return h }

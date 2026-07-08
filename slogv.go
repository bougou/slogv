// Package slogv provides klog-style verbosity levels for log/slog.
package slogv

import (
	"context"
	"log/slog"
)

// Verbose maps klog-style verbosity n to slog.Level(-n).
//
// slog treats lower numeric levels as more verbose (Debug/-4 < Info/0),
// so the positive verbosity is negated to match slog.Level.
func Verbose(verbosity int) slog.Level {
	return slog.Level(-verbosity)
}

// verboseLogger wraps any slog.Logger with klog-style V(n) support.
type verboseLogger struct {
	*slog.Logger
	threshold *slog.LevelVar
}

func newVerboseLogger(logger *slog.Logger, threshold *slog.LevelVar) *verboseLogger {
	return &verboseLogger{Logger: logger, threshold: threshold}
}

// VerboseLogger wraps logger with klog-style V(n) while preserving slog.Logger methods.
// level is the minimum verbosity threshold for V() calls on this logger.
func VerboseLogger(logger *slog.Logger, level slog.Level) *verboseLogger {
	lv := &slog.LevelVar{}
	lv.Set(level)
	return newVerboseLogger(logger, lv)
}

// V returns a logger at klog-style verbosity v, using the wrapped logger's handler.
func (l *verboseLogger) V(v int) *slog.Logger {
	return slog.New(&vHandler{
		Handler:   l.Handler(),
		level:     Verbose(v),
		threshold: l.threshold,
	})
}

// With returns a verboseLogger with additional attributes.
func (l *verboseLogger) With(args ...any) *verboseLogger {
	return &verboseLogger{Logger: l.Logger.With(args...), threshold: l.threshold}
}

// WithGroup returns a verboseLogger with an additional group name.
func (l *verboseLogger) WithGroup(name string) *verboseLogger {
	return &verboseLogger{Logger: l.Logger.WithGroup(name), threshold: l.threshold}
}

// SetLevel changes the minimum verbosity threshold for V() on this logger.
func (l *verboseLogger) SetLevel(level slog.Level) {
	l.threshold.Set(level)
}

// vHandler remaps any log call (Info/Debug/...) to a fixed verbosity level.
type vHandler struct {
	slog.Handler
	level     slog.Level
	threshold *slog.LevelVar
}

func (h *vHandler) Enabled(ctx context.Context, _ slog.Level) bool {
	if h.level < h.threshold.Level() {
		return false
	}
	return h.Handler.Enabled(ctx, h.level)
}

func (h *vHandler) Handle(ctx context.Context, r slog.Record) error {
	r.Level = h.level
	return h.Handler.Handle(ctx, r)
}

func (h *vHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return &vHandler{
		Handler:   h.Handler.WithAttrs(attrs),
		level:     h.level,
		threshold: h.threshold,
	}
}

func (h *vHandler) WithGroup(name string) slog.Handler {
	return &vHandler{
		Handler:   h.Handler.WithGroup(name),
		level:     h.level,
		threshold: h.threshold,
	}
}

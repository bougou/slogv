// Package slogv provides klog-style verbosity levels for log/slog.
//
// Use [VerboseLogger] when the handler level and V() threshold should be
// controlled independently (two-layer filtering). Use [VerboseLoggerWith]
// when both should share a single [slog.LevelVar] (one knob).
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
// level is the initial minimum verbosity threshold for V() calls on this logger.
//
// VerboseLogger owns an internal [slog.LevelVar] for the threshold, separate from
// the handler's [slog.HandlerOptions.Level]. A log from V(n) must pass both filters:
// the wrapper threshold and the handler level. Set the handler to the maximum
// verbosity you might emit, then tune the effective verbosity via this wrapper or
// [verboseLogger.SetLevel].
//
// For a single shared level, use [VerboseLoggerWith] instead.
func VerboseLogger(logger *slog.Logger, level slog.Level) *verboseLogger {
	lv := &slog.LevelVar{}
	lv.Set(level)
	return newVerboseLogger(logger, lv)
}

// VerboseLoggerWith wraps logger with klog-style V(n) using threshold as the V()
// minimum verbosity. Unlike [VerboseLogger], no separate [slog.LevelVar] is allocated.
//
// Pass the same *slog.LevelVar pointer used in the handler's [slog.HandlerOptions.Level]
// to control handler filtering and V() threshold together. [verboseLogger.SetLevel]
// and [slog.LevelVar.Set] on that variable both update the shared level.
//
// If threshold is not the handler's Level, behavior matches two-layer filtering:
// changing the threshold only affects V() gating, not the handler.
//
// threshold must not be nil; use [VerboseLogger] when you do not have an
// existing [slog.LevelVar]. A nil threshold panics.
func VerboseLoggerWith(logger *slog.Logger, threshold *slog.LevelVar) *verboseLogger {
	if threshold == nil {
		panic("slogv: VerboseLoggerWith: threshold must not be nil")
	}
	return newVerboseLogger(logger, threshold)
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
// When the logger was created with [VerboseLoggerWith] using the same
// *slog.LevelVar as the handler's Level, this also changes the handler level.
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

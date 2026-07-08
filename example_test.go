package slogv_test

import (
	"bytes"
	"fmt"
	"log/slog"

	"github.com/bougou/slogv"
)

func removeTimeAttr(groups []string, a slog.Attr) slog.Attr {
	if a.Key == slog.TimeKey {
		return slog.Attr{}
	}
	return a
}

func ExampleVerboseLogger() {
	var buf bytes.Buffer
	var handlerLevel slog.LevelVar
	handlerLevel.Set(slogv.Verbose(8))
	slogger := slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{
		Level:       &handlerLevel,
		ReplaceAttr: removeTimeAttr,
	}))
	logger := slogv.VerboseLogger(slogger, slogv.Verbose(6))

	logger.Info("normal log")
	logger.V(6).Info("shown at V6")
	logger.V(7).Info("hidden at V7")

	logger = logger.With("component", "api")
	logger.V(6).Info("with attrs")

	fmt.Print(buf.String())
	// Output:
	// level=INFO msg="normal log"
	// level=DEBUG-2 msg="shown at V6"
	// level=DEBUG-2 msg="with attrs" component=api
}

func ExampleVerboseLogger_setLevel() {
	var buf bytes.Buffer
	var handlerLevel slog.LevelVar
	handlerLevel.Set(slogv.Verbose(8))
	slogger := slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{
		Level:       &handlerLevel,
		ReplaceAttr: removeTimeAttr,
	}))
	logger := slogv.VerboseLogger(slogger, slogv.Verbose(6))

	logger.V(7).Info("hidden at V6 threshold")

	logger.SetLevel(slogv.Verbose(8))
	logger.V(7).Info("shown after level change")

	fmt.Print(buf.String())
	// Output:
	// level=DEBUG-3 msg="shown after level change"
}

func ExampleVerboseLoggerWith() {
	var buf bytes.Buffer
	var level slog.LevelVar
	level.Set(slogv.Verbose(8))
	slogger := slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{
		Level:       &level,
		ReplaceAttr: removeTimeAttr,
	}))
	logger := slogv.VerboseLoggerWith(slogger, &level)

	logger.V(7).Info("shown at V8")
	logger.SetLevel(slogv.Verbose(6))
	logger.V(7).Info("hidden after unified level change")
	logger.V(6).Info("shown at V6")

	fmt.Print(buf.String())
	// Output:
	// level=DEBUG-3 msg="shown at V8"
	// level=DEBUG-2 msg="shown at V6"
}

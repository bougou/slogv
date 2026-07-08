package slogv

import (
	"log/slog"
	"testing"
)

func TestVerboseLoggerWith_nilThresholdPanics(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Fatal("expected panic for nil threshold")
		}
	}()
	VerboseLoggerWith(slog.Default(), nil)
}

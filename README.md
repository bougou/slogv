# slogv

[中文文档](README_zh-CN.md)

klog-style verbosity levels for Go's [`log/slog`](https://pkg.go.dev/log/slog).

`slogv` lets you use familiar `V(n)` calls while keeping the standard structured logging API, handlers, and attributes from `slog`.

## Why slogv?

[klog](https://github.com/kubernetes/klog) popularized verbosity-based logging with `V(0)`, `V(1)`, `V(2)`, … where higher numbers mean more detail. Go's `log/slog` uses fixed levels (`Debug`, `Info`, `Warn`, `Error`) with numeric values where **lower** numbers are more verbose.

`slogv` bridges the two:

- `V(n)` works like klog — pass a positive integer verbosity
- Under the hood, levels map to `slog.Level(-n)` so they fit slog's ordering
- You keep using `slog` handlers (`TextHandler`, `JSONHandler`, custom handlers), `With`, `WithGroup`, and context-aware logging

## Installation

```bash
go get github.com/bougou/slogv
```

Requires Go 1.21 or later.

## Quick start

```go
package main

import (
	"log/slog"
	"os"

	"github.com/bougou/slogv"
)

func main() {
	// Handler level: maximum verbosity the handler will emit (e.g. V(8) => level -8)
	var handlerLevel slog.LevelVar
	handlerLevel.Set(slogv.Verbose(8))

	base := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: &handlerLevel,
	}))

	// Logger threshold: minimum V() level enabled on this logger (e.g. V(6) => level -6)
	logger := slogv.VerboseLogger(base, slogv.Verbose(6))

	logger.Info("always logged at Info level")

	logger.V(6).Info("logged when threshold <= V(6)")
	logger.V(7).Info("hidden while threshold is V(6)")

	logger.SetLevel(slogv.Verbose(8))
	logger.V(7).Info("logged after raising threshold to V(8)")
}
```

## API

### `Verbose(verbosity int) slog.Level`

Maps klog-style verbosity `n` to `slog.Level(-n)`.

### `VerboseLogger(logger *slog.Logger, level slog.Level) *verboseLogger`

Wraps a `slog.Logger` with `V(n)` support. The `level` argument is the **initial minimum verbosity threshold** for `V()` on this wrapper — calls like `V(7)` are dropped when `7` is above the current threshold.

VerboseLogger allocates its own `slog.LevelVar` for the threshold, **independent** from the handler's `HandlerOptions.Level`. Use this when you want two-layer filtering: set the handler to the maximum verbosity you might emit, and tune the effective verbosity on the wrapper (similar to klog's `-v` flag).

### `VerboseLoggerWith(logger *slog.Logger, threshold *slog.LevelVar) *verboseLogger`

Same `V(n)` wrapper, but uses an existing `*slog.LevelVar` as the threshold instead of allocating a new one. `threshold` must not be nil — use `VerboseLogger` when you do not have an existing `LevelVar`; a nil value panics.

**Shared level (single knob):** pass the **same** `*slog.LevelVar` pointer to both `HandlerOptions.Level` and `VerboseLoggerWith`. `SetLevel` and `LevelVar.Set` then update handler filtering and the `V()` threshold together.

**Separate levels (two-layer):** if `threshold` is a different `LevelVar` from the handler's, behavior is the same as `VerboseLogger` — you must update both to change output.

Returned value supports:

| Method | Description |
|--------|-------------|
| `V(v int) *slog.Logger` | Logger that emits at verbosity `v` |
| `With(args ...any)` | Add attributes (returns `*verboseLogger`) |
| `WithGroup(name string)` | Add a group (returns `*verboseLogger`) |
| `SetLevel(level slog.Level)` | Change the `V()` threshold at runtime |
| All `*slog.Logger` methods | e.g. `Info`, `Debug`, `Warn`, `Error` |

### Choosing between `VerboseLogger` and `VerboseLoggerWith`

| Constructor | Threshold storage | Typical use |
|-------------|-------------------|-------------|
| `VerboseLogger(..., level)` | New internal `LevelVar` | Two-layer filtering: handler ceiling + runtime `-v` on the wrapper |
| `VerboseLoggerWith(..., &level)` | Your `*slog.LevelVar` | Single knob when `&level` is also the handler's `Level` |

### Two levels of filtering

With `VerboseLogger`, logging appears only when **both** filters allow it:

1. **Handler level** (`slog.HandlerOptions.Level`) — configured on the underlying `slog` handler
2. **VerboseLogger threshold** — configured via `VerboseLogger(..., level)` or `SetLevel`

Typical setup: set the handler level to the maximum verbosity you might ever emit, and use the `VerboseLogger` threshold for the effective runtime verbosity.

With `VerboseLoggerWith` and a **shared** `*slog.LevelVar`, both checks read the same value, so one level controls everything. `SetLevel` on the wrapper and `LevelVar.Set` on the shared variable are equivalent.

## Examples

Run the package examples:

```bash
go test -run Example -v
```

See [`example_test.go`](example_test.go) for expected output.

## How it works

`V(n)` returns a `slog.Logger` backed by a custom handler that:

1. Checks whether verbosity `n` meets the wrapper's threshold
2. Remaps the record level to `slog.Level(-n)` before passing it to your handler
3. Delegates `WithAttrs` / `WithGroup` to the underlying handler

Normal calls on the wrapper (`logger.Info(...)`) behave like the underlying `slog.Logger` without verbosity remapping.

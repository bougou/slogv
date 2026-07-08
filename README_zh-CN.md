# slogv

[English](README.md)

为 Go 标准库 [`log/slog`](https://pkg.go.dev/log/slog) 提供 klog 风格的 `V(n)` 详细级别支持。

`slogv` 让你在保留 `slog` 结构化日志、Handler、属性链等能力的同时，使用熟悉的 `V(0)`、`V(1)`、`V(2)` … 写法。

## 为什么需要 slogv？

[klog](https://github.com/kubernetes/klog) 用 `V(n)` 表示详细级别：数字越大，日志越详细。Go 的 `log/slog` 则使用 `Debug`、`Info`、`Warn`、`Error` 等固定级别，且**数值越小越详细**（例如 Debug=-4，Info=0）。

`slogv` 在两者之间做映射：

- 对外 API 与 klog 一致：`V(n)` 使用正整数
- 内部将 `n` 映射为 `slog.Level(-n)`，符合 slog 的级别顺序
- 可继续使用 `TextHandler`、`JSONHandler`、自定义 Handler，以及 `With`、`WithGroup` 等能力

## 安装

```bash
go get github.com/bougou/slogv
```

需要 Go 1.21 及以上版本。

## 快速开始

```go
package main

import (
	"log/slog"
	"os"

	"github.com/bougou/slogv"
)

func main() {
	// Handler 级别：底层 handler 允许输出的最大详细度（例如 V(8) 对应 level -8）
	var handlerLevel slog.LevelVar
	handlerLevel.Set(slogv.Verbose(8))

	base := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: &handlerLevel,
	}))

	// Logger 阈值：此 logger 上 V() 启用的最低详细度（例如 V(6) 对应 level -6）
	logger := slogv.VerboseLogger(base, slogv.Verbose(6))

	logger.Info("普通 Info 日志，始终按 Info 级别输出")

	logger.V(6).Info("阈值为 V(6) 时可见")
	logger.V(7).Info("阈值为 V(6) 时不可见")

	logger.SetLevel(slogv.Verbose(8))
	logger.V(7).Info("将阈值提高到 V(8) 后可见")
}
```

## API 说明

### `Verbose(verbosity int) slog.Level`

将 klog 风格的正整数 `n` 映射为 `slog.Level(-n)`。

### `VerboseLogger(logger *slog.Logger, level slog.Level) *verboseLogger`

包装 `slog.Logger` 并支持 `V(n)`。参数 `level` 是当前 logger 的 **最低详细度阈值** — 当 `V(7)` 的 7 高于当前阈值时，该调用会被丢弃。

返回值支持：

| 方法 | 说明 |
|------|------|
| `V(v int) *slog.Logger` | 以详细级别 `v` 输出的 logger |
| `With(args ...any)` | 添加属性（返回 `*verboseLogger`） |
| `WithGroup(name string)` | 添加分组（返回 `*verboseLogger`） |
| `SetLevel(level slog.Level)` | 运行时修改 `V()` 阈值 |
| 所有 `*slog.Logger` 方法 | 如 `Info`、`Debug`、`Warn`、`Error` |

### 两层过滤

日志要真正输出，需**同时**通过两层过滤：

1. **Handler 级别**（`slog.HandlerOptions.Level`）— 配置在底层 `slog` handler 上
2. **VerboseLogger 阈值** — 通过 `VerboseLogger(..., level)` 或 `SetLevel` 配置

常见做法：将 handler 级别设为可能输出的最大详细度，用 `VerboseLogger` 阈值控制运行时实际详细度（类似 klog 的 `-v` 参数）。

## 示例

运行包内示例：

```bash
go test -run Example -v
```

预期输出见 [`example_test.go`](example_test.go)。

## 实现原理

`V(n)` 返回的 `slog.Logger` 使用自定义 handler：

1. 判断详细级别 `n` 是否达到 wrapper 的阈值
2. 将日志记录的级别重映射为 `slog.Level(-n)` 后交给你的 handler
3. 将 `WithAttrs` / `WithGroup` 委托给底层 handler

在 wrapper 上直接调用（如 `logger.Info(...)`）与底层 `slog.Logger` 行为一致，不会做 verbosity 重映射。

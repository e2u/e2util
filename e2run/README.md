# e2run

在 goroutine 裡跑一次或循環跑函式（可帶 context、sleep）。

Run a function once or in a loop on a goroutine, with optional context and sleep.

子目錄 `groupedcmd` 目前為空佔位。

The `groupedcmd` subpackage is currently an empty stub.

## 安裝 / Installation

```bash
go get github.com/e2u/e2util/e2run
```

## 功能 / Features

- `GoRunner(fn func())`：背景跑一次
- `GoLoopRunner(fn func(), sleepSec int64)`：固定秒數間隔循環；`sleepSec <= 0` 會當 1 秒
- `GoLoopRunnerContext(ctx context.Context, fn func(), sleepSec int64)`：`ctx.Done()` 時停止
- `GoLoopRunnerWithoutSleep(fn func())`：不休息、忙等循環（佔 CPU，少用）

## 用法 / Usage

```go
import (
    "context"
    "github.com/e2u/e2util/e2run"
)

// 背景跑一次 / run once in background
e2run.GoRunner(func() { doWork() })

// 每 5 秒循環，ctx 取消時停 / loop every 5s, stop on ctx cancel
ctx, cancel := context.WithCancel(context.Background())
e2run.GoLoopRunnerContext(ctx, func() { poll() }, 5)
defer cancel()

// 固定間隔循環，無 ctx / fixed interval, no context
e2run.GoLoopRunner(func() { flush() }, 30)
```

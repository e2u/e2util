# e2context

檢查 `context` 是否仍有效，然後呼叫 cancel 並確認已取消，全程以 logrus 輸出狀態日誌。

Check whether a `context.Context` is still active, cancel it via its `CancelFunc`, and confirm cancellation — logging each step with logrus.

## 安裝 / Installation

```bash
go get github.com/e2u/e2util/e2context
```

## 功能 / Features

- **`CheckAndCancelContext(ctx context.Context, cancel context.CancelFunc)`**
  - 先檢查 `ctx.Done()` 判斷 context 是否已取消；
  - 若仍有效則呼叫 `cancel()` 取消之；
  - 再次檢查 `ctx.Done()` 確認取消已生效；
  - 每一步都以 `logrus.Error` 輸出狀態（Error 等級日誌，便於觀察）。
  - Checks `ctx.Done()` for an already-cancelled context, calls `cancel()` if still active, then verifies cancellation took effect. Every step is logged at `Error` level via logrus.

## 用法 / Usage

```go
package main

import (
    "context"

    "github.com/e2u/e2util/e2context"
)

func main() {
    ctx, cancel := context.WithCancel(context.Background())
    // cancel() 已確認被呼叫後即可釋放，之後 ctx.Done() 會閉合
    // After this call, ctx.Done() is closed and dependent goroutines can exit.
    e2context.CheckAndCancelContext(ctx, cancel)
}
```

搭配 goroutine 使用：context 取消後，監聽 `<-ctx.Done()` 的工作會收到通知。

Pair with goroutines: once cancelled, workers blocked on `<-ctx.Done()` are released.

```go
package main

import (
    "context"

    "github.com/e2u/e2util/e2context"
)

func main() {
    ctx, cancel := context.WithCancel(context.Background())
    done := make(chan struct{})

    go func() {
        <-ctx.Done()
        close(done)
    }()

    e2context.CheckAndCancelContext(ctx, cancel)
    <-done // worker has observed the cancellation
}
```

## 注意事項 / Notes

- 所有日誌均以 logrus **Error 等級**輸出（即使狀態正常），這是刻意設計方便除錯觀察；日誌量敏感時請自行調整 logrus 層級。All log lines use logrus Error level by design; adjust your logrus level if noisy.
- 若 context 已被取消，函式不會重複呼叫 `cancel()`，直接返回。If already cancelled, `cancel()` is not called again.
- 單調遞增：本包只取消 context，不會建立新的。This package only cancels contexts; it never creates them.
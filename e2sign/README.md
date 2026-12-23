# e2sign

把 OS 訊號對應到回呼函式，註冊後在背景 goroutine 裡持續接收並執行對應的回呼。

Map OS signals to callback functions; once registered, a background goroutine keeps receiving signals and runs the matching callbacks.

## 安裝 / Installation

```bash
go get github.com/e2u/e2util/e2sign
```

## 功能 / Features

- **`type Task struct`**：描述一個訊號任務。`Signal os.Signal` 為要監聽的訊號，`Func func()` 為對應的回呼。Describes a signal task: `Signal` is the OS signal, `Func` the callback.
- **`RegisterSignTask(task map[os.Signal]func())`**
  - 以 `signal.Notify` 註冊 map 中所有訊號；
  - 啟動一個背景 goroutine 無限迴圈監聽，收到訊號即執行對應回呼；
  - 未在 map 中的訊號不會被攔截，仍走預設行為。
  - Registers all signals in the map via `signal.Notify`, then a background goroutine loops forever dispatching each received signal to its callback. Signals not in the map keep their default behaviour.

## 用法 / Usage

優雅退出（graceful shutdown）例子：

```go
package main

import (
    "fmt"
    "os"
    "syscall"

    "github.com/e2u/e2util/e2sign"
)

func main() {
    // 註冊 SIGTERM / SIGINT / SIGHUP 的回呼
    // Register callbacks for SIGTERM, SIGINT and SIGHUP.
    e2sign.RegisterSignTask(map[os.Signal]func(){
        syscall.SIGTERM: func() {
            fmt.Println("SIGTERM received, shutting down...")
            os.Exit(0)
        },
        syscall.SIGINT: func() {
            fmt.Println("SIGINT received, shutting down...")
            os.Exit(0)
        },
        syscall.SIGHUP: func() {
            fmt.Println("SIGHUP received, reloading config...")
            // 重新載入設定，程式繼續執行 / reload config and keep running
        },
    })

    fmt.Println("worker running; send a signal to test...")
    select {} // 保持程式存活；實際專案可換成伺服器 ListenAndServe
    // Keep the program alive; in real projects use e.g. http server instead.
}
```

```bash
go run . &
kill -TERM <pid>   # 觸發 SIGTERM 回呼 / triggers the SIGTERM callback
kill -HUP <pid>    # 觸發 SIGHUP 回呼 / triggers the SIGHUP callback
```

## 注意事項 / Notes

- **回呼在背景 goroutine 執行**，請確保回呼本身是執行緒安全的（避免與其他 goroutine 競共享資料）。Callbacks run in a background goroutine — make sure they are safe for concurrent use.
- 內部訊號通道緩衝大小為 1；短時間連發大量訊號時可能漏接中間的訊號。The internal channel is buffered with size 1; rapid bursts may drop intermediate signals.
- `RegisterSignTask` 會常駐迴圈且沒有停止機制，重複呼叫會重複註冊同一訊號。The listener loop never stops; calling it twice for the same signal registers duplicate handlers.
- 回呼若不自動結束程式（如 `os.Exit` 或通知主流程），進程不會因收到訊號而退出。Callbacks do not stop the process by themselves unless they do so explicitly.

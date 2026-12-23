# e2os

作業系統輔助：檔案是否存在、工作目錄、重試、行程訊號、systemd unit、本機 IPv4。

OS helpers: file existence, working directory, retries, process signals, systemd unit text, host IPv4.

環境變數請用 `e2env`，不在本套件。

Environment variables live in `e2env`, not this package.

## 安裝 / Installation

```bash
go get github.com/e2u/e2util/e2os
```

## 功能 / Features

- **檔案／目錄 / Files & dirs**：
  - `FileExists(path string) bool` — 空字串直接 false
  - `ChdirToAppRoot() error` — go run/go test 時切到 go.mod 目錄；編譯後的 binary 切到 binary 所在目錄
  - `GetExecDir() (string, error)` — binary 所在目錄（go-build 臨時目錄時回傳 cwd）
  - `MustGetwd() string` — 當前目錄，失敗則 panic
  - `ChangeWorkdir(dir ...string) error`
- **重試 / Retry**：`RetryRun(maxRetry int, sleep time.Duration, fn func(retryCount int) error) error` — 最多跑 maxRetry 次，最後一次失敗不再 sleep；回調參數爲 0 起的重試序號
- **網路／服務 / Net & service**：
  - `ExternalIP() (string, error)` — 第一個非 loopback 網卡的 IPv4
  - `InitSystemdService() (string, error)` — 依當前 binary 路徑、工作目錄、用戶、時區生成 systemd unit 文本（Type=simple、Restart=on-success）
  - `SendSignalToProcess(processName string, signal os.Signal) error` — 用 `pgrep` 找進程名並向所有匹配 PID 發送信號（5 秒超時）

## 用法 / Usage

```go
import (
    "fmt"
    "syscall"
    "time"

    "github.com/e2u/e2util/e2os"
)

// 檔案與工作目錄
if e2os.FileExists("config.toml") {
    _ = e2os.ChdirToAppRoot()
}
dir := e2os.MustGetwd()

// 重試：最多 3 次，每次間隔 1 秒
err := e2os.RetryRun(3, time.Second, func(i int) error {
    fmt.Println("attempt", i)
    return ping()
})

// 網路
ip, err := e2os.ExternalIP()

// systemd unit 文本
unitText, err := e2os.InitSystemdService()

// 發送信號（依賴 pgrep）
_ = e2os.SendSignalToProcess("my-daemon", syscall.SIGTERM)
```

## 注意事項 / Notes

- `ExternalIP` 需機器有已啓用的網卡；無網絡時回傳錯誤。
- `SendSignalToProcess` 依賴系統 `pgrep`，會向所有匹配進程名發送信號，謹慎使用。
- `InitSystemdService` 生成的是模板文本，需自行處理佔位參數（如 `--env=prod`）並按目標系統調整。
- `ChdirToAppRoot` 在找不到 go.mod 且非 binary 環境時會回傳錯誤。

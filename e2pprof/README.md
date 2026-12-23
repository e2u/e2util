# e2pprof

在 `127.0.0.1` 隨機埠啟動 `net/http/pprof`，埠號與 URL 寫進 log。

Start `net/http/pprof` on a random `127.0.0.1` port; the port and URL are logged.

## 安裝 / Installation

```bash
go get github.com/e2u/e2util/e2pprof
```

## 功能 / Features

- **`Init(ctx context.Context)`**：於背景 goroutine 中以 `sync.Once` 啟動 pprof HTTP 服務
  - 監聽 `127.0.0.1:0`（系統指派隨機埠），僅本機可存取
  - 以 logrus 印出埠號與完整 URL：`http://127.0.0.1:<port>/debug/pprof`
  - 重複呼叫只生效一次；listen 失敗時記錄錯誤並結束

## 用法 / Usage

```go
package main

import (
    "context"

    "github.com/e2u/e2util/e2pprof"
)

func main() {
    e2pprof.Init(context.Background())
    // log: pprof port: <port>
    // log: http://127.0.0.1:<port>/debug/pprof

    // 取 CPU profile 30 秒：
    // go tool pprof -http=:18081 http://127.0.0.1:<port>/debug/pprof/profile?seconds=30
    // goroutine：
    // curl 'http://127.0.0.1:<port>/debug/pprof/goroutine?debug=1'

    select {} // 保持主程式運行 / keep main alive
}
```

## 注意事項 / Notes

- 服務只綁定 `127.0.0.1`，不會對外開放；如需遠端分析請自行做 SSH tunnel 或反向代理。
- pprof 端點會洩漏執行中程式的內部狀態，勿將埠號曝光到不受信任的環境。
- `Init` 是非阻塞的（背景 goroutine），不需要另外呼叫關閉；`ctx` 只用來建立 listener。

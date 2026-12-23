# e2net

網路工具的命名空間（namespace）：本套件本身只含 `doc.go` 的套件文件，不導出任何函數；實際實現在子套件中。

Namespace for network helpers: this package itself only carries `doc.go` and exports no functions; the real implementations live in sub-packages.

## 子套件 / Sub-packages

- [`proxychecker`](proxychecker) — 透過 HTTP/SOCKS 代理請求目標 URL，並用正則檢查回應是否合預期（代理可用性檢測、延遲量測）

## 安裝 / Installation

```bash
go get github.com/e2u/e2util/e2net/proxychecker
```

## 用法 / Usage

```go
import (
    "context"
    "log"

    "github.com/e2u/e2util/e2net/proxychecker"
)

resp := proxychecker.CheckProxy(context.Background(), "socks5://127.0.0.1:9050",
    proxychecker.DefaultRequest("https://example.com/"))
if resp.Error != nil {
    log.Fatal(resp.Error)
}
log.Println(resp.Proxy, resp.Status, resp.Duration)
```

## 注意事項 / Notes

- 直接 `import "github.com/e2u/e2util/e2net"` 沒有可用 API，請 import 具體子套件。
- 代理檢測需真實代理與網絡連線；細節見 [`proxychecker/README.md`](proxychecker/README.md)。

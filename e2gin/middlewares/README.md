# middlewares

`e2gin` 的中間件：請求/回應日誌記錄，以及 CSP 等安全回應標頭設定。

`e2gin` middlewares: request/response logging, and security headers such as CSP.

## 安裝 / Installation

```bash
go get github.com/e2u/e2util/e2gin/middlewares
```

## 功能 / Features

- **請求日誌 / Request logging**：`RequestLoggingMiddleware(logger *logrus.Logger) gin.HandlerFunc`
  以 logrus 記錄 method、path、query、請求體、回應體、狀態碼、client IP（非 GET 請求會讀取並還原 body）。
- **安全標頭 / Security headers**：`SecurityHeaders(config SecurityHeadersConfig) gin.HandlerFunc`
  設定 `Content-Security-Policy`，並補上 `X-Frame-Options`（預設 `SAMEORIGIN`）與 `Strict-Transport-Security`（預設 `max-age=31536000; includeSubDomains`），`OtherHeaders` 可附加任意標頭。
- **預設配置 / Defaults**：`DefaultSecurityHeaders() gin.HandlerFunc`
  預設 CSP 允許 `'self'`，img/font/media 允許 `data:`，script/style/connect/frame 額外允許 `https://challenges.cloudflare.com`。
- **來源型別 / Source types**：
  - `HostSrc{Self bool; Hosts []string}` — connect/object/worker 等
  - `ScriptStyleSrc{HostSrc; UnsafeInline bool}` — script/style，`UnsafeInline` 加入 `'unsafe-inline'`
  - `ImgFontMediaSrc{HostSrc; Data bool}` — img/font/media，`Data` 加入 `data:`
  - `ResourceSrcInterface` — 上述型別的共同介面

## 用法 / Usage

```go
package main

import (
    "github.com/e2u/e2util/e2gin/middlewares"
    "github.com/gin-gonic/gin"
    "github.com/sirupsen/logrus"
)

func main() {
    eng := gin.New()
    logger := logrus.New()

    // 請求日誌 / request logging（除錯用）
    eng.Use(middlewares.RequestLoggingMiddleware(logger))

    // 預設安全標頭 / default security headers
    eng.Use(middlewares.DefaultSecurityHeaders())

    eng.GET("/", func(c *gin.Context) {
        c.String(200, "hello")
    })

    _ = eng.Run(":8080")
}
```

自訂 CSP 來源：

```go
import "github.com/e2u/e2util/e2gin/middlewares"

mw := middlewares.SecurityHeaders(middlewares.SecurityHeadersConfig{
    ScriptSrc: middlewares.ScriptStyleSrc{
        HostSrc: middlewares.HostSrc{Self: true, Hosts: []string{"https://cdn.example.com"}},
    },
    StyleSrc: middlewares.ScriptStyleSrc{
        HostSrc:      middlewares.HostSrc{Self: true},
        UnsafeInline: true, // 允許 'unsafe-inline'
    },
    ImgSrc: middlewares.ImgFontMediaSrc{
        HostSrc: middlewares.HostSrc{Self: true},
        Data:    true, // 允許 data:
    },
    XFrameOptions:           "DENY",
    StrictTransportSecurity: "max-age=63072000; includeSubDomains",
    OtherHeaders:            map[string]string{"Referrer-Policy": "no-referrer"},
})
```

## 注意事項 / Notes

- `RequestLoggingMiddleware` 會把整個請求體與回應體讀進記憶體並寫入日誌，只建議在開發/除錯環境使用；上線環境請自行評估效能與敏感資料外洩風險。
- 未設定的 CSP 指令一律以 `default-src 'self'` 起頭，未明確允許的外部來源會被瀏覽器封鎖。
- `DefaultSecurityHeaders` 內建允許 Cloudflare Turnstile（`challenges.cloudflare.com`），如不使用 CAPTCHA 可自行改用 `SecurityHeaders` 收緊設定。
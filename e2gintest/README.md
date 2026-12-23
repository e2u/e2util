# e2gintest

用 `httptest` 註冊並呼叫單一 gin handler，不需要啟動伺服器，方便單元測試。

Register and invoke a single gin handler via `httptest`, no server needed — handy for unit tests.

## 安裝 / Installation

```bash
go get github.com/e2u/e2util/e2gintest
```

## 功能 / Features

- **`New() *Gin`**：建立測試用 helper（內部為 `gin.Default()` engine）。
- **`Request`**：描述一次呼叫
  - `RegUri` — 註冊路由用的 URI（可含 `:param` 路徑參數；預設與 `ReqUri` 相同）
  - `ReqUri` — 實際請求的 URI
  - `Method` — HTTP 方法（預設 `GET`；POST/PUT/PATCH/DELETE 可帶 `Body`）
  - `Body io.Reader` — 請求體
  - `Header http.Header` — 請求標頭
  - `Handlers []gin.HandlerFunc` — handler 鏈
- **`Run(r *Request) *CloseNotifierResponseRecorder`**：註冊路由並執行請求，回傳 `httptest.ResponseRecorder`（附加 `CloseNotify()` 通道，供 SSE/long-polling handler 使用）。

## 用法 / Usage

```go
package main

import (
    "fmt"
    "net/http"
    "strings"

    "github.com/e2u/e2util/e2gintest"
    "github.com/gin-gonic/gin"
)

func main() {
    g := e2gintest.New()

    // GET /ping / ping
    w := g.Run(&e2gintest.Request{
        ReqUri: "/ping",
        Method: http.MethodGet,
        Handlers: []gin.HandlerFunc{
            func(c *gin.Context) { c.String(200, "pong") },
        },
    })
    fmt.Println(w.Code, strings.TrimSpace(w.Body.String())) // 200 pong

    // POST，帶路徑參數 / POST with path params
    w2 := g.Run(&e2gintest.Request{
        RegUri: "/user/:id",
        ReqUri: "/user/42",
        Method: http.MethodPost,
        Body:   strings.NewReader(`{"name":"tk"}`),
        Header: http.Header{"Content-Type": []string{"application/json"}},
        Handlers: []gin.HandlerFunc{
            func(c *gin.Context) { c.String(200, "id="+c.Param("id")) },
        },
    })
    fmt.Println(w2.Code, w2.Body.String()) // 200 id=42
}
```

## 注意事項 / Notes

- 每次 `Run` 都會在 engine 上註冊一條路由，同一個 helper 執行個體請勿用相同路由路徑重複呼叫。
- 僅供測試使用；engine 使用 `gin.Default()`，會附帶 gin 的日誌/Recovery 中間件。
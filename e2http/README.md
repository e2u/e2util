# e2http

鏈式（fluent）HTTP 客戶端：設 URL、標頭、逾時、Basic/Bearer、代理、把回應解成 JSON。

Fluent HTTP client: URL, headers, timeout, Basic/Bearer auth, proxy, and JSON unmarshalling.

## 安裝 / Installation

```bash
go get github.com/e2u/e2util/e2http
```

## 功能 / Features

- **建造器 / Builder**：`Builder(ctx)` 回傳 `*Context`，所有設定方法可串聯，最後以 `Do()` 送出請求（預設 method 為 GET）。
- **請求設定 / Request**：`URL`、`Method`、`ConnectTimeout`、`UserAgent`、`ContentType`、`Proxy`
- **標頭 / Headers**：`AddHeader`、`SetHeader`、`SetHeaders`、`RemoveHeader`、`GetHeader`、`Headers`（回應標頭）
- **認證 / Auth**：`SetBasicAuth`、`SetBearerAuth`、`BasicAuth`（解析已設的 Basic 標頭）
- **請求體 / Body**：`PostJSON`、`PostForm`、`PostRaw`、`PostMultipart`、`Put`、`PutMultipart`
- **回應處理 / Response**：`StatusCode`、`Body`、`BodyString`、`Headers`、`Cookies`、`SetCookies`、`ToJSON`（解 JSON 到指標）、`Write`（把回應寫到 io.Writer）
- **除錯 / Debug**：`DumpRequest`、`DumpResponse`（寫入 io.Writer，可含 body）
- **錯誤 / Errors**：`Errors()` 回傳鏈上累積的所有錯誤（不 panic）
- **MIME**：`GetContentType(filename)` 依附檔名推斷 Content-Type
- **設定 / Config**：`Config`（address/port/base_url/logger，供服務整合用）、`GetLoggerFormat`

## 用法 / Usage

GET 並把 JSON 回應解到結構：

```go
import (
    "context"
    "fmt"
    "log"
    "time"

    "github.com/e2u/e2util/e2http"
)

type Payload struct {
    ID int `json:"id"`
}

var out Payload
h := e2http.Builder(context.Background()).
    URL("https://example.com/api").
    SetBearerAuth("token").
    ConnectTimeout(5 * time.Second).
    ToJSON(&out).
    Do()
if errs := h.Errors(); len(errs) > 0 {
    log.Fatal(errs)
}
fmt.Println(h.StatusCode(), out)
```

POST JSON 並讀取原始回應：

```go
import (
    "context"
    "fmt"
    "strings"

    "github.com/e2u/e2util/e2http"
)

h := e2http.Builder(context.Background()).
    URL("https://example.com/api").
    SetBasicAuth("user", "pass").
    PostJSON(strings.NewReader(`{"name":"e2"}`)).
    Do()

fmt.Println(h.BodyString())                       // 原始 body
fmt.Println(h.Headers().Get("Content-Type"))      // 回應標頭
for _, c := range h.Cookies() { fmt.Println(c.Name) }
```

除錯輸出（dump 請求與回應到 stdout）：

```go
import (
    "context"
    "os"

    "github.com/e2u/e2util/e2http"
)

h := e2http.Builder(context.Background()).
    URL("https://example.com/").
    DumpRequest(os.Stdout, true).
    DumpResponse(os.Stdout, false).
    Do()
```

## 注意事項 / Notes

- `Proxy(p)` 目前為 no-op（測試期間已停用代理設定），代理檢測請用 [`e2net/proxychecker`](../e2net/proxychecker)。
- `Do()` 會把整個回應 body 讀進記憶體；大檔案下載請自行改用 `net/http`。
- 例子中的 URL 需真實網絡連線；單元測試見 `http_test.go`。

# proxychecker

透過指定 HTTP/SOCKS 代理去請求目標 URL，並用正則檢查回應是否符合預期。

Fetch a target URL through an HTTP/SOCKS proxy and match the response with regexes.

## 安裝 / Installation

```bash
go get github.com/e2u/e2util/e2net/proxychecker
```

## 功能 / Features

- **`DefaultRequest(location string) *Request`**：建預設請求——Chrome UA、`DefaultTimeout`（30s）、跟隨重定向、期望 `HTTP/x.x 200 OK`（`DefaultExpect`）、排除 4xx/5xx（`DefaultNotExpect`）
- **鏈式設定 / Builders**：
  - `WithExpect(reg *regexp.Regexp)` / `WithNotExpect(reg)` — 回應行匹配規則
  - `WithTimeout(d)`、`WithHttpMethod(m)`、`WithUserAgent(s)`、`WithFollowRedirects(bool)`
  - `CombineHeaders(h http.Header)` / `ReplaceHeaders(h)` — 合併或替換請求頭
  - `WithDumpResponse(w io.Writer)` — 把實際回應另存一份到 writer
- **`CheckProxy(ctx, proxy, target) *Response`**：執行檢測，回傳
  - `Status`（狀態碼）、`Proxy`、`Target`、`Duration`（耗時）
  - `MatchExpect` / `MatchNotExpect`（是否命中 expect / 避開 not-expect）
  - `Error`
- **常數／變數 / Defaults**：`DefaultUserAgent`、`DefaultTimeout`、`DefaultExpect`、`DefaultNotExpect`、`DefaultHeader`

## 用法 / Usage

```go
import (
    "context"
    "log"
    "regexp"
    "time"

    "github.com/e2u/e2util/e2net/proxychecker"
)

target := proxychecker.DefaultRequest("https://example.com/").
    WithTimeout(10 * time.Second).
    WithExpect(regexp.MustCompile(`(?i)example`))

resp := proxychecker.CheckProxy(context.Background(),
    "socks5://127.0.0.1:9050", target)
if resp.Error != nil {
    log.Fatal(resp.Error)
}
log.Printf("proxy=%s status=%d duration=%s expect=%v notExpect=%v",
    resp.Proxy, resp.Status, resp.Duration, resp.MatchExpect, resp.MatchNotExpect)
```

## 注意事項 / Notes

- **需真實代理與網絡**：測試需環境變數 `E2UTIL_PROXY`（如 `socks5://127.0.0.1:9050`），未設定時 test 會 skip。
- 底層使用 [`e2http`](../../e2http)，其 `Proxy` 目前爲 no-op，代理實際是否生效依 e2http 實現為準。
- `MatchNotExpect` 的語義是「至少一行不匹配 not-expect」即 true，與直覺相反，使用時請留意源碼。

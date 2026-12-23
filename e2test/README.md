# e2test

測試輔助：gin HTTP 呼叫、隨機英文詞、列印分隔線、工作目錄定位。僅供測試使用。

Test helpers: gin HTTP calls, random English words, separator lines, and working-directory lookup. For tests only.

## 安裝 / Installation

```bash
go get github.com/e2u/e2util/e2test
```

## 功能 / Features

- **Gin HTTP / HTTP calls**（回傳 `*httptest.ResponseRecorder`）：
  - `Get(r *gin.Engine, url string, header http.Header, params url.Values)` — GET，`params` 會附加到 query
  - `PostJSON(r *gin.Engine, url string, header http.Header, body any)` — POST，body 自動轉 JSON
  - `PutJSON(...)` — PUT，同上
  - `Any(r *gin.Engine, method string, url string, header http.Header, body any)` — 通用；body 可為 `io.Reader`、`string`、`[]byte` 或任意可 JSON 序列化型別
- **隨機文字 / Random text**：
  - `InitWords() error` — 載入英文詞庫（快取到 `os.TempDir()/e2u_test_all_en_words.json`，快取不存在時從網路下載）
  - `RandomWord() string`、`RandomWords(minNumber, maxNumber int64) []string`、`RandomPhrase(minWords, maxWords int64) string`
  - `AllTypes`、`TypeString` / `TypeInt` / `TypeBool` / `TypeFloat` — 型別常數
- **輸出 / Output**：`Line(params ...any)` — 依參數列印重複字元；可傳 `string`（字元，預設空字串）、`int`（次數，預設 80）、`bool`（true 時跳過列印）
- **環境 / Env**：`Chroot()` — 在 `-test.v` 模式下向上尋找含 `go.mod` 的目錄並 chdir

## 用法 / Usage

```go
package main

import (
    "fmt"
    "net/http"
    "net/url"

    "github.com/e2u/e2util/e2test"
    "github.com/gin-gonic/gin"
)

func main() {
    eng := gin.New()
    eng.GET("/ping", func(c *gin.Context) { c.String(200, "pong") })

    // GET / get
    w := e2test.Get(eng, "/ping", nil, url.Values{"q": []string{"x"}})
    fmt.Println(w.Code, w.Body.String()) // 200 pong

    // POST JSON
    w2 := e2test.PostJSON(eng, "/ping", http.Header{"X-Token": []string{"t"}}, map[string]any{"name": "tk"})
    _ = w2

    // 隨機文字 / random text
    fmt.Println(e2test.RandomWord())
    fmt.Println(e2test.RandomWords(3, 6))
    fmt.Println(e2test.RandomPhrase(3, 6))

    // 分隔線 / separator
    e2test.Line("-", 40)
    e2test.Line("=", 20)
    e2test.Line("-", 10, true) // 不列印
}
```

## 注意事項 / Notes

- `RandomWord` / `RandomWords` / `RandomPhrase` 首次呼叫會自動載入詞庫；離線且無快取時會失敗（錯誤被 `e2exec.SilentError` 吞掉），建議在 `TestMain` 先呼叫 `InitWords()` 並檢查錯誤。
- 所有 HTTP helper 直接對 `*gin.Engine.ServeHTTP` 呼叫，不需要啟動監聽；日誌會以 logrus Info 層級輸出 `[METHOD] url`。
- 本套件僅供測試/開發使用，不要在正式服務程式碼中引用。
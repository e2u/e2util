# e2html

用 Go 組合 HTML 標籤與屬性：文字自動跳脫、void 元素（如 `br`、`img`）只輸出開始標籤、標籤名白名單驗證。

Build HTML tags and attributes in Go: text is escaped, void elements (`br`, `img`, …) emit a start tag only, and tag names are whitelist-validated.

## 安裝 / Installation

```bash
go get github.com/e2u/e2util/e2html
```

## 功能 / Features

- **標籤 / Tags**：
  - `T(name string, args ...any) TAG` — 通用標籤；參數可為 `TAG`、`[]TAG`、`Attr`、`string`/`Text`
  - `Div(args ...any) TAG` — `div` 捷徑
  - `TS[T TAG | []TAG](t T) TAG` — 把單個或一組 TAG 合併成一個 TAG
  - `Doctype(t string) string` — 產生 `<!DOCTYPE …>`，輸入經驗證（僅英數字/空格/連字號），無效時退回 `html`
- **屬性 / Attributes**：
  - `A(key string, value any) Attr` — 單屬性；`Attr.Set` 可連續串接
  - `Attr.String()` — 按 key 排序輸出；`bool` 值只在 true 時輸出 `key="key"`；`nil` 輸出裸 `key`
- **型別 / Types**：`TAG`、`Attr`、`Text`（`Text` 不跳脫，給已信任的 HTML 片段用）
- **安全 / Safety**：標籤名白名單（非法名稱整段跳脫為文字）、`string` 參數與屬性值一律 `html.EscapeString` 跳脫

## 用法 / Usage

```go
package main

import (
    "fmt"

    h "github.com/e2u/e2util/e2html"
)

func main() {
    page := h.TS([]h.TAG{
        h.TAG(h.Doctype("html")),
        h.T("html",
            h.T("body",
                h.Div(h.A("class", "box"), "hello"),
                h.T("br"),
                h.T("img", h.A("src", "/logo.png"), h.A("alt", "logo")),
            ),
        ),
    })
    fmt.Println(page)
    // <!DOCTYPE html><html><body><div class="box">hello</div><br><img src="/logo.png" alt="logo"></body></html>

    // 屬性好寫法 / chainable attributes
    fmt.Println(h.A("id", "main").Set("class", "wrap").Set("hidden", false))
    //  id="main" class="wrap"（hidden=false 不輸出）

    // 文字跳脫 / escaping
    fmt.Println(h.Div("<script>alert(1)</script>"))
    // <div>&lt;script&gt;alert(1)&lt;/script&gt;</div>

    // 巢狀與註解 / nesting and comment
    fmt.Println(h.T("div",
        h.T("span", "a"),
        h.T("span", "b"),
    ))
}
```

## 注意事項 / Notes

- `string` 型參數會被跳脫；要輸出原始 HTML 請用 `h.Text("…")` 包起來（自行承擔 XSS 風險）。
- void 元素（`area`、`base`、`br`、`col`、`embed`、`hr`、`img`、`input`、`link`、`meta`、`param`、`source`、`track`、`wbr`）不會有結束標籤。
- 標籤名需符合 `^[A-Za-z][A-Za-z0-9:-]*$`，否則整個名稱被跳脫成純文字（防注入）。
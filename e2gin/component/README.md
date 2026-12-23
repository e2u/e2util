# component

`e2gin` 的分頁元件：從 gin 查詢參數解析分頁/排序選項，用 gorm 查詢列表並產生 HTML 分頁列。

Pagination component for `e2gin`: parses pagination/sort options from gin query params, queries a list via gorm, and renders an HTML pagination bar.

## 安裝 / Installation

```bash
go get github.com/e2u/e2util/e2gin/component
```

## 功能 / Features

- **分頁查詢 / Pagination query**：`PaginationList[T any](c *gin.Context, model T, dbQuery *gorm.DB, opts ...*PaginationOption) (*PaginationResult[[]T], error)`
  泛型函式：自動 Count + Limit/Offset + Order，回傳結構化結果。
- **查詢參數常數 / Query param names**：
  - `_ps`（每頁數量，預設 10）、`_pn`（頁碼，預設 1）
  - `_of`（排序欄位，預設 `created_at`，可逗號分隔多欄）、`_od`（排序方向，僅 `ASC` / `DESC`，預設 `DESC`）
- **選項 / `PaginationOption`**：`DisablePagination`、`PrePage`、`Page`、`Offset`、`OrderField`、`OrderDirection`、`DisableHtmlBar`、`DisableHeadCount`、`HeadCountName`、`DisableContentRange`
- **結果 / `PaginationResult[T]`**：`Items`、`Total`、`Pages`、`PrePage`、`Offset`、`Page`、`CurrentPages`、`Html`（分頁列 HTML）、`OrderField`、`OrderDirection`
- **回應標頭 / Headers**：自動設定 `X-Total-Count` 與 `Content-Range: items a-b/total`（可用選項關閉）
- **URL 組建 / URL builder**：`BuildQueryUri(c *gin.Context, nv map[string]any, replaceQuery bool) string`
  在現行查詢參數上覆蓋鍵值並編碼；`replaceQuery=true` 時忽略原有查詢參數。

## 用法 / Usage

```go
package main

import (
    "log"
    "net/http/httptest"

    "github.com/e2u/e2util/e2gin/component"
    "github.com/gin-gonic/gin"
    "gorm.io/gorm"
)

type Photo struct {
    ID   uint
    Name string
}

func listPhotos(c *gin.Context, db *gorm.DB) {
    // 查詢範例：GET /photos?_pn=2&_ps=10&_of=id&_od=ASC
    prs, err := component.PaginationList(c, Photo{}, db, &component.PaginationOption{
        DisableHtmlBar: true, // API 服務可關掉 HTML 分頁列
    })
    if err != nil {
        log.Println(err)
        return
    }
    log.Printf("total=%d pages=%d items=%d", prs.Total, prs.Pages, prs.CurrentPages)
    for _, item := range prs.Items {
        log.Println(item)
    }
}

func main() {
    // 測試環境示範 / demonstrate with a test context
    w := httptest.NewRecorder()
    c, _ := gin.CreateTestContext(w)
    c.Request = httptest.NewRequest("GET", "/photos?_pn=1&_ps=5&_od=ASC", nil)

    uri := component.BuildQueryUri(c, map[string]any{"_pn": 2}, false)
    log.Println(uri) // /photos?_od=ASC&_pn=2
}
```

分頁列的 HTML 為 `<div class="pagination-wrapper"><ul class="pagination">…</ul></div>`，可直接輸出到模板（`prs.Html` 為 `*template.HTML`，不會被跳脫）。

## 注意事項 / Notes

- 排序欄位會經白名單驗證（僅 `字母/數字/底線`，可含一層 `table.column`），無效值回傳錯誤，避免 SQL 注入。
- `model` 參數會傳給 `dbQuery.Model(model)`，用來決定資料表。
- 查詢參數優先於 `PaginationOption` 的預設值（`PrePage`、`Page`、`OrderField`、`OrderDirection`）。
- `DisablePagination=true` 時會忽略 Limit/Offset，一次取出全部資料。

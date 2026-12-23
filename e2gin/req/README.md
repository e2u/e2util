# req

解析 RESTful API 查詢參數（排序、分頁、過濾、範圍），格式對齊 [react-admin / FakeRest](https://github.com/marmelab/FakeRest)。

Parse RESTful query parameters (sort, pagination, filter, range) in a react-admin / FakeRest compatible format.

## 安裝 / Installation

```bash
go get github.com/e2u/e2util/e2gin/req
```

## 功能 / Features

- **排序 / Sort**：`ParseSortPayload(s string) (SortPayload, error)`
  輸入 JSON 陣列 `["field", "ORDER"]`；解析失敗時回傳預設 `id` / `ASC`。
- **分頁 / Pagination**：`ParsePaginationPayload(s string) (PaginationPayload, error)`
  輸入 JSON 物件 `{"page": 2, "perPage": 20}`；預設 `Page=1`、`PerPage=10`。
- **過濾 / Filter**：`ParseFilterPayload(s string) ([]Filter, error)`
  輸入 FakeRest 風格 JSON，如 `{"price@gte": 100}`，解析出 `Field`、`Value`、`Operator`、`Symbol`。
  支援的操作符：`@eq`、`@neq`、`@eq_any`、`@neq_any`、`@inc_any`、`@q`、`@lt`、`@lte`、`@gt`、`@gte`、`@like`、`@nlike`、`@is_null`、`@is_not_null`、`@is_empty`；無操作符後綴時預設視為 `@eq`。
- **範圍 / Range**：`ParseRangePayload(s string) (RangePayload, error)`
  支援 `type=start-end`（如 `age=18-65`）或 JSON 陣列 `[18, 65]` 兩種格式。

## 用法 / Usage

```go
package main

import (
    "fmt"
    "log"

    "github.com/e2u/e2util/e2gin/req"
)

func main() {
    // 排序 / sort
    sort, err := req.ParseSortPayload(`["published_at", "DESC"]`)
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println(sort.Field, sort.Order) // published_at DESC

    // 分頁 / pagination
    page, _ := req.ParsePaginationPayload(`{"page": 2, "perPage": 20}`)
    fmt.Println(page.Page, page.PerPage) // 2 20

    // 過濾 / filter
    filters, _ := req.ParseFilterPayload(`{"price@gte": 100, "author@like": "Gibson", "title": "Dune"}`)
    for _, f := range filters {
        fmt.Println(f.Field, f.Operator, f.Symbol, f.Value)
        // price @gte >= 100 / author @like ILIKE Gibson / title @eq = Dune
    }

    // 範圍 / range
    r, _ := req.ParseRangePayload("created_at=100-200")
    fmt.Println(r.Type, r.Start, r.End) // created_at 100 200
}
```

在 gin handler 中搭配 `c.Query(...)` 使用：

```go
import (
    "github.com/e2u/e2util/e2gin/req"
    "github.com/gin-gonic/gin"
)

func listPhotos(c *gin.Context) {
    page, _ := req.ParsePaginationPayload(`{"page": ` + c.Query("_page") + `, "perPage": 10}`)
    sort, _ := req.ParseSortPayload(`["id", "DESC"]`)
    _ = page
    _ = sort
    // 再依 payload 組合 gorm 查詢…
}
```

## 注意事項 / Notes

- 輸入皆為 JSON 字串格式；格式錯誤時回傳 `error`，`ParseSortPayload` 會同時給出預設值（`id` / `ASC`）。
- `Filter.Operator` 保留原始 `@xxx` 後綴，`Symbol` 是對應的 SQL 運算子（如 `>=`、`ILIKE`），方便直接拼進 SQL；`@lte` 的 Symbol 含尾端空白（源碼現況）。
- 本包只做參數解析，不會執行資料庫查詢，需自行搭配 gorm 等使用。

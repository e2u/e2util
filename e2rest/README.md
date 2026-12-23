# e2rest

Gorm 上的薄 REST 風格 CRUD 輔助。`Create` / `Update` / `Delete` / `DeleteMany` 已接好；其餘查詢函式目前為佔位。

Thin Gorm REST-style CRUD helpers. `Create` / `Update` / `Delete` / `DeleteMany` are implemented; the query functions are stubs.

## 安裝 / Installation

```bash
go get github.com/e2u/e2util/e2rest
```

## 功能 / Features

| 函數 / Function | 簽名 / Signature | 說明 / Meaning |
| --- | --- | --- |
| `Create[T]` | `(db *gorm.DB, obj T) (T, error)` | `db.Create(obj)`，回同一物件 |
| `Update[T]` | `(db *gorm.DB, obj T) (T, error)` | `db.Updates(obj)`（按主鍵／條件更新） |
| `Delete[T]` | `(db *gorm.DB, obj T) error` | 佔位，永遠回 `nil`，不執行刪除 |
| `DeleteMany[T]` | `(db *gorm.DB, objs []T) error` | 佔位，永遠回 `nil` |
| `GetList` / `GetOne` / `GetMany` / `GetManyReference` / `UpdateMany` | `(db *gorm.DB)` | 佔位，未實現 / unimplemented stubs |

泛型 `T` 通常是 `*YourModel` 或 `YourModel`。

`T` is typically `*YourModel` or `YourModel`.

## 用法 / Usage

```go
package main

import (
    "github.com/e2u/e2util/e2rest"
    "gorm.io/gorm"
)

type User struct {
    ID   uint
    Name string
}

func main() {
    var db *gorm.DB // 你自己的 gorm 連線 / your gorm connection

    // 建立：回傳物件與 DB 填入的主鍵
    created, err := e2rest.Create(db, &User{Name: "ada"})
    if err != nil {
        panic(err)
    }

    // 更新（例如先改欄位再 Save 式 Updates）
    created.Name = "Ada L."
    updated, err := e2rest.Update(db, created)
    if err != nil {
        panic(err)
    }
    _ = updated
}
```

注意 / Caution:

- `Update` 執行 `db.Updates(obj)`：要麼物件有主鍵，要麼先用 `db.Model(...)` 建好條件；零值欄位（`""`、`0`、`false`）會被跳過。
- `Delete` / `DeleteMany` 是佔位（回 `nil` 但不刪除），要刪除請直接使用 `db.Delete(&obj)`。

`Update` runs `db.Updates(obj)`: zero-valued fields are skipped. `Delete` / `DeleteMany` are stubs — use `db.Delete(&obj)` directly for now.

# e2model

HTTP JSON Patch 操作模型，以及帶 error 欄位的 `NullBool`。

HTTP JSON Patch model plus a `NullBool` that carries an error.

## 安裝 / Installation

```bash
go get github.com/e2u/e2util/e2model
```

## 功能 / Features

### HttpPatch（JSON Patch 操作 / JSON Patch operation）

- 欄位 / Fields：
  - `Op string` — 操作類型，must be one of the constants below
  - `From string` — `move` / `copy` 操作的來源路徑 / source path for `move` / `copy`
  - `Path string` — 目標屬性路徑（如資料表欄位）/ target attribute path (e.g. table column)
  - `Value any` — 操作值 / operation value
  - `Extension any` — 擴充欄位 / extension values
- 操作常數 / Op constants：`HttpPatchOpTest`、`HttpPatchOpRemove`、`HttpPatchOpAdd`、`HttpPatchOpReplace`、`HttpPatchOpMove`、`HttpPatchOpCopy`
- **`(*HttpPatch) AllowOp(allows []string) bool`** — 檢查目前請求的 op 是否在允許列表中 / checks whether the op is within the allowed list
- **`(*HttpPatch) AllowPath(allows []string) bool`** — 檢查要修改的 path 是否在允許列表中 / checks whether the target path is within the allowed list

### NullBool（可帶錯誤的 bool / bool with error）

- **`NullBool`** — 內嵌 `sql.NullBool`（提供 `Valid`、`Bool`），另加 `Error error` 欄位 / embeds `sql.NullBool` (`Valid`, `Bool`) plus an `Error` field
- **`NewNullBool(b bool, err error) *NullBool`** — 建立實例；`err != nil` 時 `Valid` 為 false / constructor; `Valid` is false when `err != nil`

## 用法 / Usage

```go
package main

import (
    "errors"
    "fmt"

    "github.com/e2u/e2util/e2model"
)

func main() {
    // JSON Patch：改 name 欄位 / patch the "name" field
    p := &e2model.HttpPatch{
        Op:    e2model.HttpPatchOpReplace,
        Path:  "name",
        Value: "Ada",
    }

    allowed := []string{e2model.HttpPatchOpReplace, e2model.HttpPatchOpAdd}
    if p.AllowOp(allowed) && p.AllowPath([]string{"name", "email"}) {
        fmt.Println("patch allowed")
    }

    // move / copy 使用 From / move and copy use From
    mv := &e2model.HttpPatch{
        Op:   e2model.HttpPatchOpMove,
        From: "/address",
        Path: "/billing_address",
    }
    fmt.Println(mv.AllowOp([]string{e2model.HttpPatchOpMove})) // true

    // NullBool
    ok := e2model.NewNullBool(true, nil)
    fmt.Println(ok.Valid, ok.Bool) // true true

    bad := e2model.NewNullBool(false, errors.New("db error"))
    fmt.Println(bad.Valid, bad.Error) // false db error
}
```

## 注意事項 / Notes

- `AllowOp` / `AllowPath` 是純字串比對，端點（如 `e2db.Connect.Patch`）可用它在套用到資料庫前做白名單過濾 / These are plain allow-list checks; handlers such as `e2db.Connect.Patch` use them to whitelist operations before touching the database.
- `NullBool` 通常用於「查詢結果可能帶錯誤」的回傳值（例如 `e2db.Connect.Exists`）/ `NullBool` is typically returned by queries that may fail (e.g. `e2db.Connect.Exists`); check `Error` first, then `Valid` / `Bool`.

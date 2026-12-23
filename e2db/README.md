# e2db Documentation

## 項目概覽 / Project Overview

`e2db` 是 `e2util` 工具庫中的一個子包，提供了一個基於 `gorm` 的數據庫操作框架。它支持多種數據庫（如 MySQL、PostgreSQL、SQLite），實現讀寫分離、自動遷移、JSONB 字段存儲、軟刪除模型和日誌記錄。此包適用於需要高效數據庫操作的應用場景，例如數據存儲、查詢和模型管理。

`e2db` is a sub-package of the `e2util` library, providing a database operation framework based on `gorm`. It supports multiple databases (e.g., MySQL, PostgreSQL, SQLite), implements read-write separation, auto-migration, JSONB field storage, soft delete models, and logging. This package is suitable for applications requiring efficient database operations, such as data storage, querying, and model management.

---

## 使用方法 / Usage

### 1. 初始化數據庫連接 / Initializing Database Connection

Use the `New` function to create a database connection with read-write separation.

```go
package main

import (
"fmt"
"github.com/e2u/e2util/e2db"
)

func main() {
// Configure database connection
cfg := &e2db.Config{
Writer:  "host=localhost port=5432 user=postgres password=pass dbname=mydb sslmode=disable",
Readers: []string{"host=localhost port=5432 user=postgres password=pass dbname=mydb sslmode=disable"},
Driver:  "postgres",
}
conn, err := e2db.New(cfg)
if err != nil {
fmt.Println("Failed to initialize database:", err)
return
}
fmt.Println("Database connection initialized")
}
```

### 2. 計數查詢 / Counting Records

Use the `Count` method to count records matching a query.

```go
package main

import (
"context"
"fmt"
"github.com/e2u/e2util/e2db"
)

type User struct {
ID   uint
Name string
}

func main() {
cfg := &e2db.Config{Writer: "file::memory:?cache=shared", Driver: "sqlite"}
conn, _ := e2db.New(cfg)
ctx := context.Background()

// Count users with a specific name
count, err := conn.Count(ctx, &User{}, true, "name = ?", "Alice")
if err != nil {
fmt.Println("Count failed:", err)
return
}
fmt.Println("Count:", count.Int64)
}
```

### 3. 保存並預加載模型 / Saving and Preloading a Model

Use `DBHandler` to save a model and preload its associations.

```go
package main

import (
"context"
"fmt"
"github.com/e2u/e2util/e2db"
)

type User struct {
ID      uint
Name    string
Profile Profile
}

type Profile struct {
ID     uint
UserID uint
Bio    string
}

func main() {
cfg := &e2db.Config{Writer: "file::memory:?cache=shared", Driver: "sqlite"}
conn, _ := e2db.New(cfg)
ctx := context.Background()

// Create a DBHandler for User
handler := e2db.NewDBHandler[User](conn)
user := User{Name: "Bob"}

// Save and preload the user with associations
savedUser, err := handler.SaveAndPreload(ctx, user)
if err != nil {
fmt.Println("Save and preload failed:", err)
return
}
fmt.Println("Saved user:", savedUser.Name)
}
```

### 4. 自動遷移模型 / Auto-Migrating Models

Use `AutoMigrate` to automatically create or update database tables based on models.

```go
package main

import (
"context"
"fmt"
"github.com/e2u/e2util/e2db"
)

type Product struct {
ID   uint
Name string
}

func main() {
cfg := &e2db.Config{Writer: "file::memory:?cache=shared", Driver: "sqlite"}
conn, _ := e2db.New(cfg)
ctx := context.Background()

// Auto-migrate the Product model
err := conn.AutoMigrate(ctx, &Product{})
if err != nil {
fmt.Println("Auto-migrate failed:", err)
return
}
fmt.Println("Table migrated successfully")
}
```

### 5. 創建 PostgreSQL 模式 / Creating PostgreSQL Schemas

Use `CreateSchema` to create PostgreSQL schemas (only supported for PostgreSQL).

```go
package main

import (
"context"
"fmt"
"github.com/e2u/e2util/e2db"
)

func main() {
cfg := &e2db.Config{
Writer: "host=localhost port=5432 user=postgres password=pass dbname=mydb sslmode=disable",
Driver: "postgres",
}
conn, _ := e2db.New(cfg)
ctx := context.Background()

// Create a new schema
err := conn.CreateSchema(ctx, "public")
if err != nil {
fmt.Println("Create schema failed:", err)
return
}
fmt.Println("Schema created successfully")
}
```

### 6. 檢查記錄是否存在 / Checking if a Record Exists

Use `Exists` to check if a record exists in the database.

```go
package main

import (
"context"
"fmt"
"github.com/e2u/e2util/e2db"
)

type User struct {
ID   uint
Name string
}

func main() {
cfg := &e2db.Config{Writer: "file::memory:?cache=shared", Driver: "sqlite"}
conn, _ := e2db.New(cfg)
ctx := context.Background()

// Check if a user exists
exists := conn.Exists(&User{}, "name = ?", true, "Alice")
if exists.Error != nil {
fmt.Println("Check failed:", exists.Error)
return
}
fmt.Println("Exists:", exists.Bool)
}
```

### 7. 使用 JSONB 字段存儲數據 / Storing Data with JSONB Fields

Use `JSONBArray` and `JSONBMap` to store JSONB data in the database.

```go
package main

import (
"fmt"
"github.com/e2u/e2util/e2db"
)

type Product struct {
ID         uint
Name       string
Attributes e2db.JSONBMap
}

func main() {
cfg := &e2db.Config{Writer: "file::memory:?cache=shared", Driver: "sqlite"}
conn, _ := e2db.New(cfg)

// Create a product with JSONB attributes
product := Product{
Name: "Laptop",
Attributes: e2db.JSONBMap{Data: map[string]any{
"color": "silver",
"price": 999.99,
}},
}
err := conn.RW().Create(&product).Error
if err != nil {
fmt.Println("Create failed:", err)
return
}
fmt.Println("Product created with JSONB attributes")
}
```

### 8. JSON Patch 更新 / Patching Records

Use `Patch` to apply `e2model.HttpPatch` operations to a record. Only whitelisted ops / paths are allowed.

```go
import (
    "context"

    "github.com/e2u/e2util/e2db"
    "github.com/e2u/e2util/e2model"
)

patchs := []*e2model.HttpPatch{
    {Op: e2model.HttpPatchOpReplace, Path: "name", Value: "Ada"},
}
err := conn.Patch(ctx, &User{}, patchs)
```

### 9. 表結構管理 / Table Management

- `Truncate(ctx, cascad bool, tables ...any)` — 清空資料表（可選擇 CASCADE）/ truncate tables, optionally cascading
- `DropTables(ctx, tables ...any)` / `DropCascadTables(ctx, tables ...any)` — 刪除資料表 / drop tables
- `CreateUniqueIndexWithNulls(ctx, tableName, indexName string, dropExists bool, columns ...string)` — 建立含 NULL 欄位的唯一索引 / create unique indexes over nullable columns
- `FixPGSequenceValue(db *gorm.DB, tableName, column string)` — 修正 PostgreSQL sequence 值 / resync a PostgreSQL sequence

```go
if err := conn.Truncate(ctx, true, &User{}); err != nil {
    // handle error
}
err := conn.CreateUniqueIndexWithNulls(ctx, "users", "uniq_email", true, "email")
```

### 10. 基類模型 / Base Models

- `Model` — 實體自增主鍵 `PKAID` 加上 `CreatedAt` / `UpdatedAt` 時間戳 / physical auto-increment primary key with timestamps
- `ModelWithSoftDelete` — 在 `Model` 上加 `gorm.DeletedAt` 軟刪除 / adds soft delete on top of `Model`

### 11. 更新輔助函數 / Update Helpers

`Make*Update` 系列函數用於自組 `map[string]any` 更新條件：只在值有變化時才寫入 map（指針版可透過 `allowNil` 允許設為 NULL）。

The `Make*Update` helpers populate a `map[string]any` update payload only when the value actually changes (pointer variants accept `allowNil` to set NULL).

```go
import (
    "github.com/shopspring/decimal"
    "github.com/e2u/e2util/e2db"
)

um := map[string]any{}
e2db.MakeUpdates(um, existsPrice, newPrice, "price", true)
e2db.MakeDecimalUpdate(um, existsBalance, newBalance, "balance")
e2db.MakeFloatUpdate(um, existsScore, newScore, "score", 0.001)
e2db.MakePtrFloatUpdate(um, existsRatio, &ratio, "ratio", 0.001, true)
e2db.MakeTimeUpdate(um, existsTime, t, "last_seen_at")
```

### 12. 其他 JSONB 類型 / More JSONB Types

- `JSONBHandler[T]` — 以 `{"data": ...}` 包裹的泛型 JSONB 欄位基類 / generic wrapper storing values under `{"data": ...}`
- `JSONBArray` / `JSONBMap` — 序列化時直接輸出 `[...]` / `{...}`（向後相容舊的 `data` 包裹格式）/ serialize as bare arrays / objects while still reading the legacy wrapped format
- `JSONBMapArray` — `[]e2map.Map` 的 JSONB 欄位 / JSONB field of `[]e2map.Map`
- `JSONBScan[T](model T, value any)` / `JSONBValue[T](model T)` — 對實作 `JSONB` 介面的模型做 Scan / Value / generic Scan / Value helpers for models implementing `JSONB`

---

## 安裝步驟 / Installation Steps

1. **確保 Go 環境**
確認已安裝 Go（建議使用 1.16 或以上版本），並設置好 `GOPATH`。
2. **下載項目**
在終端運行以下命令：
```bash
go get -u github.com/e2u/e2util/e2db
```
3. **驗證安裝**
在代碼中導入 `github.com/e2u/e2util/e2db`，運行 `go build` 或 `go run`，若無錯誤則安裝成功。

1. **Ensure Go Environment**
Confirm Go (version 1.16 or higher recommended) is installed and `GOPATH` is set.
2. **Download the Package**
Run the following command in your terminal:
```bash
go get -u github.com/e2u/e2util/e2db
```
3. **Verify Installation**
Import `github.com/e2u/e2util/e2db` in your code and run `go build` or `go run`. Success indicates proper installation.

---

## 功能描述 / Features

- **讀寫分離**：支持主寫從讀（RW/RO）模式，通過 `RO` 和 `RW` 方法選擇數據庫連接。
- **多數據庫支持**：支持 MySQL、PostgreSQL 和 SQLite，自動檢測和配置數據庫類型。
- **自動遷移**：`AutoMigrate` 自動創建或更新數據庫表結構。
- **JSONB 存儲**：`JSONBArray` 和 `JSONBMap` 支持存儲 JSONB 數據，適用於 PostgreSQL。
- **軟刪除模型**：`ModelWithSoftDelete` 提供軟刪除功能，自動記錄刪除時間。
- **計數和存在檢查**：`Count` 和 `Exists` 方法支持高效查詢記錄數量和存在性。
- **日誌記錄**：集成 `gorm` 日誌，支持慢查詢記錄和自定義日誌配置。
- **模式管理**：`CreateSchema` 支持在 PostgreSQL 中創建模式。
- **錯誤處理**：提供詳細錯誤信息，支持自動創建數據庫和初始化 SQL 執行。
- **JSON Patch**：`Patch` 配合 `e2model.HttpPatch` 做白名單欄位更新。
- **表結構管理**：`Truncate`、`DropTables`、`CreateUniqueIndexWithNulls`、`FixPGSequenceValue`。
- **基類模型**：`Model`（主鍵＋時間戳）、`ModelWithSoftDelete`（軟刪除）。
- **更新輔助**：`MakeUpdates`、`MakeDecimalUpdate`、`MakeFloatUpdate`、`MakePtr*Update`、`MakeTimeUpdate`。
- **連線選項**：`RW(opts ...*Option)` / `RO(opts ...*Option)`，`RO` 以 round-robin 選擇讀庫，`Option{Debug: true}` 開啟 SQL 日誌。

- **Read-Write Separation**: Supports read-write separation (RW/RO) mode, selecting database connections via `RO` and `RW` methods.
- **Multi-Database Support**: Supports MySQL, PostgreSQL, and SQLite, with automatic detection and configuration.
- **Auto-Migration**: `AutoMigrate` automatically creates or updates database table structures.
- **JSONB Storage**: `JSONBArray` and `JSONBMap` support storing JSONB data, suitable for PostgreSQL.
- **Soft Delete Model**: `ModelWithSoftDelete` provides soft delete functionality, automatically recording deletion time.
- **Counting and Existence Check**: `Count` and `Exists` methods enable efficient record counting and existence checks.
- **Logging**: Integrates `gorm` logging, supporting slow query logging and custom log configuration.
- **Schema Management**: `CreateSchema` supports creating schemas in PostgreSQL.
- **Error Handling**: Provides detailed error information, supporting automatic database creation and initialization SQL execution.
- **JSON Patch**: `Patch` applies whitelisted `e2model.HttpPatch` operations.
- **Table Management**: `Truncate`, `DropTables`, `CreateUniqueIndexWithNulls`, `FixPGSequenceValue`.
- **Base Models**: `Model` (PK + timestamps), `ModelWithSoftDelete` (soft delete).
- **Update Helpers**: `MakeUpdates`, `MakeDecimalUpdate`, `MakeFloatUpdate`, `MakePtr*Update`, `MakeTimeUpdate`.
- **Connection Options**: `RW(opts ...*Option)` / `RO(opts ...*Option)` with round-robin readers; `Option{Debug: true}` enables SQL logging.

---

## 注意事項 / Notes

- `Config` 還支持 `EnableMigrate`、`AutoCreateDatabase`、`InitSqls`（初始化 SQL）、`SQLLogSlowThreshold` 等，以及 `LoggerConfig *e2logrus.Config` / `Config` additionally supports `EnableMigrate`, `AutoCreateDatabase`, `InitSqls`, `SQLLogSlowThreshold`, and `LoggerConfig *e2logrus.Config`.
- PostgreSQL 專屬功能：`CreateSchema`、JSONB 類型、`FixPGSequenceValue` / PostgreSQL-only features: `CreateSchema`, JSONB types, `FixPGSequenceValue`.
- 本 repo 的測試使用以下 PostgreSQL 連線字串（見根目錄 README）/ tests in this repo use the following PostgreSQL connection string (see the root README):

```text
host=pgsql-dev port=5432 user=pgsql password=123456 dbname=e2util_dev sslmode=disable TimeZone=UTC application_name=e2util
```

---
```

# e2cache Documentation

## 項目概覽 / Project Overview

`e2cache` 是 `e2util` 工具庫中的一個子包，封裝了一個基於 `eko/gocache` 的緩存管理系統。它支持多種緩存後端，包括 Redis、內存緩存（基於 `patrickmn/go-cache`）和假緩存（`FakeCacheStore`），並通過統一的接口提供靈活的緩存操作。該包適用於需要高效鍵值存儲和訪問的應用場景，並允許根據配置動態選擇緩存類型。

`e2cache` is a sub-package of the `e2util` library, encapsulating a caching system based on `eko/gocache`. It supports multiple cache backends, including Redis, in-memory caching (via `patrickmn/go-cache`), and a fake cache (`FakeCacheStore`), offering a unified interface for flexible cache operations. This package is suitable for applications requiring efficient key-value storage and retrieval, with dynamic backend selection based on configuration.

---

## 使用方法 / Usage

### 1. 初始化緩存 / Initializing the Cache

Use the `New` function to create a cache instance based on configuration, supporting Redis, memory, or fake caches.

```go
package main

import (
"fmt"
"github.com/e2u/e2util/e2cache"
)

func main() {
// Configure Redis cache
cfg := &e2cache.Config{
Enable: true,
Type:   "redis",
Dsn:    "redis://localhost:6379/0",
}
cacheConn := e2cache.New(cfg)
if cacheConn.Err != nil {
fmt.Println("Initialization failed:", cacheConn.Err)
return
}
fmt.Println("Redis cache initialized")
}
```

### 2. 設置和獲取緩存 / Setting and Getting Cache

Use `Set` and `Get` methods to store and retrieve cache data.

```go
package main

import (
"context"
"fmt"
"github.com/e2u/e2util/e2cache"
)

func main() {
cfg := &e2cache.Config{Type: "memory"}
cacheConn := e2cache.New(cfg)
ctx := context.Background()

// Set cache
err := cacheConn.Set(ctx, "user:1", "Alice", nil)
if err != nil {
fmt.Println("Set failed:", err)
return
}

// Get cache
value, err := cacheConn.Get(ctx, "user:1")
if err != nil {
fmt.Println("Get failed:", err)
return
}
fmt.Println("Cache value:", value) // "Alice"
}
```

### 3. 帶 TTL 的緩存操作 / Cache with TTL

Use `GetWithTTL` to retrieve a value and its remaining time-to-live, and set expiration via `store.Option`.

```go
package main

import (
"context"
"fmt"
"time"
"github.com/eko/gocache/lib/v4/store"
"github.com/e2u/e2util/e2cache"
)

func main() {
cfg := &e2cache.Config{Type: "memory"}
cacheConn := e2cache.New(cfg)
ctx := context.Background()

// Set cache with expiration
opts := []store.Option{store.WithExpiration(5 * time.Second)}
cacheConn.Set(ctx, "temp_key", 123, opts...)

// Get value and TTL
value, ttl, err := cacheConn.GetWithTTL(ctx, "temp_key")
if err != nil {
fmt.Println("Get failed:", err)
return
}
fmt.Println("Value:", value, "TTL:", ttl) // Value: 123 TTL: ~5s
}
```

### 4. 刪除和清空緩存 / Deleting and Clearing Cache

Use `Delete` to remove a single key and `Clear` to wipe all cache data.

```go
package main

import (
"context"
"fmt"
"github.com/e2u/e2util/e2cache"
)

func main() {
cfg := &e2cache.Config{Type: "memory"}
cacheConn := e2cache.New(cfg)
ctx := context.Background()

// Set and delete a single key
cacheConn.Set(ctx, "key1", "value1", nil)
cacheConn.Delete(ctx, "key1")
value, _ := cacheConn.Get(ctx, "key1")
fmt.Println("After delete:", value) // nil

// Set and clear all cache
cacheConn.Set(ctx, "key2", "value2", nil)
cacheConn.Clear(ctx)
value, _ = cacheConn.Get(ctx, "key2")
fmt.Println("After clear:", value) // nil
}
```

### 5. 使用假緩存 / Using Fake Cache

If an invalid cache type is specified, it defaults to `FakeCacheStore`, simulating cache behavior without storing data.

```go
package main

import (
"context"
"fmt"
"github.com/e2u/e2util/e2cache"
)

func main() {
cfg := &e2cache.Config{Type: "unknown"}
cacheConn := e2cache.New(cfg)
ctx := context.Background()

// Set and get using fake cache
cacheConn.Set(ctx, "key", "value", nil)
value, _ := cacheConn.Get(ctx, "key")
fmt.Println("Fake cache value:", value) // nil
}
```

### 6. 直接使用 FakeCacheStore / Using FakeCacheStore Directly

`NewFakeCacheStore[T]()` 可建立型別化的假存儲（`Get` 回傳零值、其餘操作均為 no-op），適合測試或禁用緩存。

`NewFakeCacheStore[T]()` creates a typed fake store (`Get` returns the zero value; all other operations are no-ops), useful for tests or disabling caching.

```go
import (
    "context"
    "fmt"

    "github.com/e2u/e2util/e2cache"
)

func main() {
    fc := e2cache.NewFakeCacheStore[string]()
    _ = fc.Set(context.Background(), "k", "v")
    v, _ := fc.Get(context.Background(), "k")
    fmt.Println(v, fc.GetType()) // "" fake
}
```

---

## 配置 / Configuration

`Config` 欄位 / fields：

| 欄位 / field | 說明 / description |
| --- | --- |
| `Enable bool` | 由上層（如 `e2app` 的 `[cache]` 設定）決定是否啟用緩存 / gating flag used by上層 (e.g. `e2app` `[cache]` config); `e2cache.New` 本身不看此欄位 / `e2cache.New` itself does not inspect it |
| `Type string` | `redis`、`memory`，其他值（含空字串）一律 fallback 到 fake / `redis`, `memory`; any other value (including empty) falls back to fake |
| `Dsn string` | `redis` 類型的連線字串，例如 `redis://localhost:6379/0` / connection URL for the `redis` type, e.g. `redis://localhost:6379/0` |

`New` 回傳的 `Connect` 內嵌 `*cache.Cache[any]`（eko/gocache），因此 `Get`、`Set`、`GetWithTTL`、`Delete`、`Invalidate`、`Clear`、`GetType` 可直接使用；初始化失敗時錯誤放在 `Connect.Err`（例如 Redis DSN 解析失敗）。

`New` returns a `Connect` embedding `*cache.Cache[any]` (eko/gocache), so `Get`, `Set`, `GetWithTTL`, `Delete`, `Invalidate`, `Clear`, and `GetType` are available directly; initialization errors (e.g. an unparsable Redis DSN) are reported via `Connect.Err`.

---

## 安裝步驟 / Installation Steps

1. **確保 Go 環境**
確認已安裝 Go（建議使用 1.16 或以上版本），並設置好 `GOPATH`。
2. **下載項目**
在終端運行以下命令：
```bash
go get -u github.com/e2u/e2util/e2cache
```
3. **驗證安裝**
在代碼中導入 `github.com/e2u/e2util/e2cache`，運行 `go build` 或 `go run`，若無錯誤則安裝成功。

1. **Ensure Go Environment**
Confirm Go (version 1.16 or higher recommended) is installed and `GOPATH` is set.
2. **Download the Package**
Run the following command in your terminal:
```bash
go get -u github.com/e2u/e2util/e2cache
```
3. **Verify Installation**
Import `github.com/e2u/e2util/e2cache` in your code and run `go build` or `go run`. Success indicates proper installation.

---

## 功能描述 / Features

- **多後端支持**：支援 Redis（`redis`）、內存（`memory`）和假緩存（`fake`）三種存儲類型。
- **緩存設置**：`Set` 方法存儲鍵值對，支持過期時間配置。
- **緩存獲取**：`Get` 和 `GetWithTTL` 方法檢索緩存值及其剩餘有效時間。
- **緩存管理**：提供 `Delete`（刪除單鍵）、`Invalidate`（失效緩存）和 `Clear`（清空緩存）功能。
- **假緩存**：`FakeCacheStore` 提供無實際存儲的模擬實現，方便測試或禁用緩存；可用 `NewFakeCacheStore[T]()` 直接建立。
- **配置驅動**：`Config{Enable, Type, Dsn}`；`Type` 為 `redis` / `memory`，其他值 fallback 到 fake；錯誤經 `Connect.Err` 回報。

- **Multi-Backend Support**: Supports Redis (`redis`), in-memory (`memory`), and fake (`fake`) storage types.
- **Cache Setting**: The `Set` method stores key-value pairs with optional expiration.
- **Cache Retrieval**: The `Get` and `GetWithTTL` methods retrieve values and their remaining TTL.
- **Cache Management**: Offers `Delete` (remove single key), `Invalidate` (invalidate cache), and `Clear` (wipe all cache) operations.
- **Fake Cache**: `FakeCacheStore` provides a no-op implementation for testing or disabling caching; build it directly with `NewFakeCacheStore[T]()`.
- **Config-Driven**: `Config{Enable, Type, Dsn}`; `Type` is `redis` / `memory`, anything else falls back to fake; errors surface via `Connect.Err`.

---

## 注意事項 / Notes

- `Type: "redis"` 需要外部 Redis 服務；`Dsn` 使用 `redis://` URL 格式，解析失敗時 `Connect.Err` 非 nil 且 `Connect.Cache` 不可用 / `Type: "redis"` requires an external Redis server; `Dsn` must be a `redis://` URL. On a parse failure `Connect.Err` is set and `Connect.Cache` is unusable.
- `memory` 類型使用 `patrickmn/go-cache`，預設永不過期（TTL 由 `store.Option` 於單次 `Set` 指定）/ the `memory` type uses `patrickmn/go-cache` with no default expiration (set per-key TTLs via `store.Option` on `Set`).
- `Enable` 欄位由 `e2app` 等在呼叫 `New` 前檢查，`e2cache.New` 本身不讀它 / `Enable` is checked by callers such as `e2app` before invoking `New`; `e2cache.New` itself ignores it.

---

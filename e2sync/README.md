# e2sync

`sync.Map` 輔助函數（長度、排序鍵、原子累加），以及泛型紅黑樹有序 map。

Helpers for `sync.Map` (length, sorted keys, atomic accumulation) plus a generic red-black tree ordered map.

## 安裝 / Installation

```bash
go get github.com/e2u/e2util/e2sync
```

## 功能 / Features

### sync.Map 輔助 / sync.Map helpers

- **`Add[T int | int64 | uint | uint64](m *sync.Map, key any, inc T) (T, bool)`** — 原子地累加 key 的值；回傳新值，第二個回傳值表示是否更新既有值（型別不符時會以 `inc` 重置該 key）/ Atomically adds `inc` to the value at `key`; returns the new value and whether an existing value was updated (a type mismatch resets the key to `inc`)
- **`SyncMapLen(lock *sync.RWMutex, m *sync.Map) uint64`** — 在讀鎖下計算 `sync.Map` 大小 / counts entries under a read lock
- **`SyncMapSortStringKeys(lock *sync.RWMutex, m *sync.Map) []string`** — 在讀鎖下回傳排序後的字串 key / returns sorted string keys under a read lock

### RBTreeMap（紅黑樹有序 map / red-black tree ordered map）

- **`NewRBTreeMap[K, V](comparer Comparer[K]) *RBTreeMap[K, V]`** — 建立紅黑樹 map，需提供鍵的比較器 / constructor; takes a key comparer
- **`(*RBTreeMap[K, V]) Store(key K, value V)`** — 寫入（同鍵覆寫）/ insert or overwrite
- **`(*RBTreeMap[K, V]) Load(key K) (V, bool)`** — 查詢 / lookup
- **`(*RBTreeMap[K, V]) InOrderTraversal(visit func(key K, value V))`** — 中序走訪（鍵由小到大）/ in-order traversal (ascending keys)
- **`(*RBTreeMap[K, V]) RangeAscending(visit func(key K, value V) bool)`** — 由小到大走訪；`visit` 回傳 `false` 即停止 / ascending walk; returning `false` stops iteration
- **`(*RBTreeMap[K, V]) RangeDescending(visit func(key K, value V) bool)`** — 由大到小走訪；`visit` 回傳 `false` 即停止 / descending walk; returning `false` stops iteration
- **`Comparer[K]`** 介面：`Compare(a, b K) int`（`<0`、`0`、`>0`）；附帶 **`StringComparer{}`** 實作 / interface plus a built-in **`StringComparer`**
- **`Node[K, V]`**、**`Color`**（`Red` / `Black`）— 底層節點結構與顏色，一般不需直接使用 / underlying node and colors; rarely needed directly

## 用法 / Usage

### sync.Map 輔助

```go
package main

import (
    "fmt"
    "sync"

    "github.com/e2u/e2util/e2sync"
)

func main() {
    var m sync.Map

    v, existed := e2sync.Add(&m, "hits", int64(1))
    fmt.Println(v, existed) // 1 false（首次寫入 / first insert）

    v, existed = e2sync.Add(&m, "hits", int64(2))
    fmt.Println(v, existed) // 3 true（累加 / accumulated）

    // lock 需與你存取 sync.Map 時使用的一致 / pass the same RWMutex you use for access
    lock := &sync.RWMutex{}
    lock.Lock()
    m.Store("name", "ada")
    lock.Unlock()

    fmt.Println(e2sync.SyncMapLen(lock, &m))                 // 2
    fmt.Println(e2sync.SyncMapSortStringKeys(lock, &m))     // [hits name]
}
```

### RBTreeMap

```go
import (
    "fmt"

    "github.com/e2u/e2util/e2sync"
)

func main() {
    tree := e2sync.NewRBTreeMap[string, int](e2sync.StringComparer{})
    tree.Store("b", 2)
    tree.Store("a", 1)
    tree.Store("b", 20) // 覆寫 / overwrite

    if v, ok := tree.Load("b"); ok {
        fmt.Println(v) // 20
    }

    tree.InOrderTraversal(func(k string, v int) {
        fmt.Println(k, v) // a 1, b 20（按鍵排序 / ordered by key）
    })

    // 回傳 false 停止走訪 / return false to stop early
    tree.RangeDescending(func(k string, v int) bool {
        fmt.Println(k, v)
        return k != "b" // b 之後停止 / stop after "b"
    })
}
```

自訂比較器（例如 int 鍵）/ Custom comparer (e.g. int keys):

```go
type IntComparer struct{}

func (IntComparer) Compare(a, b int) int {
    switch {
    case a < b:
        return -1
    case a > b:
        return 1
    default:
        return 0
    }
}

tree := e2sync.NewRBTreeMap[int, string](IntComparer{})
tree.Store(3, "c")
tree.Store(1, "a")
```

## 注意事項 / Notes

- `RBTreeMap` **內部沒有鎖**，非 goroutine-safe；並發使用時請自行加鎖 / `RBTreeMap` has no internal locking and is not goroutine-safe; synchronize externally when shared across goroutines.
- `SyncMapLen` / `SyncMapSortStringKeys` 需傳入與你保護 `sync.Map` 一致的 `*sync.RWMutex`，並由函數內部 `RLock` / pass the same `*sync.RWMutex` guarding the map; the helpers take the read lock themselves.
- `Add` 只在既有值型別與 `inc` 相同時累加；型別不符會把該 key 重設為 `inc` 並回傳 `false` / `Add` only accumulates when the existing value has the same type; on mismatch it resets the key to `inc` and returns `false`.

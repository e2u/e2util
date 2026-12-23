# e2map

`map[K]V` 的泛型輔助函式，加上帶鎖的 `Map` 型別，提供安全讀寫、型別預設值與 Base64 解碼。

Generic helpers for `map[K]V`, plus a lock-protected `Map` type with safe read/write, typed defaults, and Base64 decoding.

## 安裝 / Installation

```bash
go get github.com/e2u/e2util/e2map
```

## 功能 / Features

**泛型函式 / Generic functions**（需傳入 `*sync.RWMutex` 以保護讀寫）：

- `Keys[K, V](l, m)` / `Values[K, V](l, m)`：取出所有鍵 / 值
- `DefaultValue[K, V](l, m, key, def)`：讀值，缺鍵時回傳預設值（唯讀，不寫入）
- `LoadOrStore[K, V](l, m, key, value)`：鍵存在則回傳舊值；否則寫入並回傳 `(value, false)`
- `Get[K, V](m, k)`：從 `map[K]any` 取值並斷言為 `V`，回傳 `(值, 是否成功)`

**`Map` 型別（`map[string]any` + 內建 `sync.RWMutex`）**：

- `Set(key, value)` / `Get(key)` / `KeyExists(key)` / `Range(fn)`
- `DefaultGet(key, def)`、`DefaultString`、`DefaultInt`、`DefaultBool`：取值的同時做型別轉換，失敗回傳預設值；第二個回傳值表示是否成功
- `DecodeBase64Value(key)`：把鍵值當 Base64 字串解碼成 `[]byte`

## 用法 / Usage

```go
package main

import (
    "fmt"
    "sync"

    "github.com/e2u/e2util/e2map"
)

func main() {
    // 泛型函式：需自帶鎖
    var mu sync.RWMutex
    m := map[string]int{"a": 1}
    fmt.Println(e2map.Keys(&mu, m))              // [a]
    fmt.Println(e2map.Values(&mu, m))            // [1]
    fmt.Println(e2map.DefaultValue(&mu, m, "b", 42)) // 42
    v, loaded := e2map.LoadOrStore(&mu, m, "b", 9)
    fmt.Println(v, loaded) // 9 false（已寫入）

    // 從 map[string]any 泛型取值
    anyMap := map[string]any{"count": 10}
    n, ok := e2map.Get[string, int](anyMap, "count")
    fmt.Println(n, ok) // 10 true
    s, ok2 := e2map.Get[string, string](anyMap, "count")
    fmt.Printf("%q %v\n", s, ok2) // "" false（型別斷言失敗）

    // 帶鎖的 Map 型別
    ms := e2map.Map{"name": "e2util", "age": 18, "admin": true}
    ms.Set("city", "Taipei")
    name, _ := ms.Get("name")
    age, ok := ms.DefaultInt("age", 0)
    admin, _ := ms.DefaultBool("admin", false)
    city, _ := ms.DefaultString("city", "Unknown")
    fmt.Println(name, age, ok, admin, city) // e2util 18 true true Taipei

    ms.Range(func(key string, value any) {
        fmt.Println(key, value)
    })

    // Base64 解碼（值必須是字串）
    ms.Set("data", "aGVsbG8=")
    b, err := ms.DecodeBase64Value("data")
    fmt.Println(string(b), err) // hello <nil>
}
```

## 注意事項 / Notes

- 泛型函式（`Keys`、`Values`、`DefaultValue`、`LoadOrStore`）需自行傳入鎖；`Map` 型別內部使用**套件層級共享的** `RWMutex`，所有 `Map` 實例共用同一把鎖。
- `e2map.Get` 是型別斷言：來源值型別不符（例如來源是 `int` 但斷言 `string`）會回傳零值與 `false`。
- `DecodeBase64Value` 假設值為 `string`，型別不符會 panic；鍵不存在回傳 `errors.New("key not found")`。
- `DefaultInt` 會經 `fmt.Sprintf("%v")` 再解析，因此 `int64`、浮點字串等也能轉；`DefaultBool` 另外接受 `"true"` / `"1"` 字串。
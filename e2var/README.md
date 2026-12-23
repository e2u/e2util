# e2var

值與指標、零值預設、三元式條件的小工具集合。

Helpers for values vs pointers, zero-value defaults, and ternary-style conditionals.

## 安裝 / Installation

```bash
go get github.com/e2u/e2util/e2var
```

## 功能 / Features

### 指標 / Pointers

- `P[T any](i T) *T`：取值的指標（泛型版 `&`）。
- `MustStringValue(s *string) string`：nil 安全地解引用 `*string`，nil 回傳 `""`。

### 零值預設 / Zero-value defaults

- `NeverNull[T any](i, defVal T) T`：`i` 為零值時改用 `defVal`。
- `NeverNullPoint[T any](i, defVal T) *T`：同上，但回傳指標。
- `ValueOrDefault[T any](input, defVal T) T`：與 `NeverNull` 同義。
- `ExpectOrDefault[T, T1 any](input T, defVal T1) (T1, bool)`：嘗試把 `input` 斷言為 `T1`，成功回傳值與 `true`，失敗回傳預設值與 `false`。

### 三元式 / Ternary-style

- `IfElse[T comparable, R any](v1, v2 T, r1, r2 R) R`：`v1 == v2` 回傳 `r1`，否則 `r2`。
- `IfElseFunc[T comparable](v1, v2 T, f1, f2 func())`：同上，改為執行副作用函式。
- `TrueThen[T any](b bool, r1, r2 T) T`：`b` 為 true 回傳 `r1`。
- `NotNullThen[R any](b any, r1, r2 R) R`：`b` 非 nil（且非 nil 指標/interface）回傳 `r1`。
- `NullThen[R any](b any, r1, r2 R) R`：`b` 為 nil 回傳 `r1`。

## 用法 / Usage

```go
package main

import (
    "fmt"

    "github.com/e2u/e2util/e2var"
)

func main() {
    // 指標
    s := "hello"
    sp := e2var.P(s)             // *string
    fmt.Println(*sp)             // hello
    fmt.Println(e2var.MustStringValue(nil))  // ""（nil 安全）

    // 零值預設
    fmt.Println(e2var.NeverNull(0, 42))          // 42
    fmt.Println(e2var.NeverNull("x", "default")) // x
    fmt.Println(*e2var.NeverNullPoint("", "fb")) // fb
    n, ok := e2var.ExpectOrDefault[any, int]("not int", -1)
    fmt.Println(n, ok) // -1 false

    // 三元式
    fmt.Println(e2var.IfElse(1, 2, "same", "diff")) // diff
    fmt.Println(e2var.TrueThen(true, "yes", "no"))  // yes

    var ptr *int
    fmt.Println(e2var.NotNullThen(ptr, "not null", "is nil")) // is nil
    fmt.Println(e2var.NullThen(ptr, "is nil", "not null"))    // is nil

    // 副作用版本
    e2var.IfElseFunc(1, 2, func() { fmt.Println("eq") }, func() { fmt.Println("ne") })
    // 輸出: ne
}
```

## 注意事項 / Notes

- `P`、`NeverNullPoint` 使用 Go 1.26+ 的 `new(expr)` 語法，需要較新的 Go 版本（本 repo `go.mod` 為 go 1.27）。
- `NotNullThen`/`NullThen` 對「型別為 nil 指標或 nil interface」的 `b` 判定；傳入非 nil 指標但指向零值的情況不算 nil。
- `NeverNull` 以 `reflect` 的 `IsZero` 判定零值，對 struct、slice、map 等皆適用（nil slice/map 視為零值）。

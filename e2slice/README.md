# e2slice

切片（slice）常用操作：包含判斷、前綴/後綴匹配、去重、合併、安全取值、拷貝等。

Common slice helpers: membership tests, prefix/suffix matching, dedupe, merge, safe indexing, and copying.

## 安裝 / Installation

```bash
go get github.com/e2u/e2util/e2slice
```

## 功能 / Features

### 包含判斷 / Membership

- `IncludeString(as []string, s string) bool`：切片是否**完全等於**某元素
- `ContainString(as []string, s string) bool`：`s` 是否**包含**切片中任一元素（子字串）
- `ContainInt64(is []int64, i int64) bool` / `BoolSliceInclude(ba []bool, c bool) bool`：同上，分別針對 `int64`、`bool`
- `HasPrefix(as []string, prefix string) bool` / `HasSuffix(as []string, suffix string) bool`：切片中任一元素是否以指定前綴/後綴開頭/結尾

### 變換 / Transform

- `Copy[T any](src []T) []T`：拷貝切片
- `GetDefault[T comparable](arr []T, index int, defaultValue T) T`：安全取值，索引越界回傳預設值
- `UniqStringSlice(sr []string) []string`：去重（保留首次出現順序）
- `MergeStringSlice(src1, src2 []string) []string`：合併兩切片並去重（順序不保證）
- `HasConsecutiveNumbers[T 整數類型](nfs []T) bool`：排序後是否存在相鄰差為 1 的連續數字（長度 < 2 回傳 `false`）

### 比較 / Compare

- `CompareStringSlice(a, b []string) bool`：長度相同且排序後逐一相等則為 `true`。**注意會就地排序 `a`、`b`。**

## 用法 / Usage

```go
package main

import (
    "fmt"

    "github.com/e2u/e2util/e2slice"
)

func main() {
    as := []string{"apple", "banana", "cherry"}

    fmt.Println(e2slice.IncludeString(as, "banana"))       // true
    fmt.Println(e2slice.ContainString(as, "nan"))          // true（子字串）
    fmt.Println(e2slice.HasPrefix(as, "app"))              // true
    fmt.Println(e2slice.HasSuffix(as, "erry"))             // true
    fmt.Println(e2slice.ContainInt64([]int64{1, 2}, 2))    // true
    fmt.Println(e2slice.BoolSliceInclude([]bool{true}, true)) // true

    fmt.Println(e2slice.GetDefault(as, 10, "N/A"))         // N/A（越界）
    fmt.Println(e2slice.Copy(as))                          // [apple banana cherry]

    fmt.Println(e2slice.UniqStringSlice([]string{"a", "a", "b"}))   // [a b]
    fmt.Println(e2slice.MergeStringSlice([]string{"a"}, []string{"a", "b"})) // [a b]（順序不保證）

    fmt.Println(e2slice.HasConsecutiveNumbers([]int{3, 1, 2}))  // true（1,2 相鄰）
    fmt.Println(e2slice.HasConsecutiveNumbers([]int{1, 3, 5}))  // false

    a := []string{"b", "a"}
    b := []string{"a", "b"}
    fmt.Println(e2slice.CompareStringSlice(a, b)) // true
}
```

## 注意事項 / Notes

- `CompareStringSlice` 會**就地修改**傳入的 `a`、`b`（`sort.Strings`）；不想影響原切片請先 `Copy`。
- `MergeStringSlice` 以 map 去重，輸出順序不固定。
- `ContainString` 的語義是「切片元素是否為 `s` 的子字串」，與 `IncludeString`（元素完全相等）不同。

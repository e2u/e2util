# e2strconv

型別安全與免錯誤處理的字串轉換：泛型 `ParseInt`、忽略錯誤的 `MustParse*` 系列、Unix 時間字串解析。

Type-safe and error-free string conversion: generic `ParseInt`, `MustParse*` family that ignores errors, and Unix time string parsing.

## 安裝 / Installation

```bash
go get github.com/e2u/e2util/e2strconv
```

## 功能 / Features

### 泛型解析 / Generic parsing

- `ParseInt[T int8|int16|int32|int64|int](s string) (T, error)`：先 `TrimSpace`，再依 `T` 選擇正確 bit size 解析，回傳錯誤。

### Must 系列（忽略錯誤，失敗回傳零值）

- `MustParseInt(s string) int`
- `MustParseInt16(s string) int16`
- `MustParseInt64(s string, base, bitSize int) int64`
- `MustParseUint(s string, base, bitSize int) uint64`
- `MustParseBool(s string) bool`
- `MustParseFloat(s any) float64`：接受 `string`、`[]byte`，其他型別經 `fmt.Sprintf("%v")` 轉換；解析失敗會 **panic**（走 `e2exec.Must`）。

### 時間 / Time

- `MustParseStringUnixTime(s string) time.Time`：解析 Unix 時間字串；前 10 字元視為秒、其餘視為奈秒。

## 用法 / Usage

```go
package main

import (
    "fmt"

    "github.com/e2u/e2util/e2strconv"
)

func main() {
    // 泛型 ParseInt：依型別自動選 bit size
    v, err := e2strconv.ParseInt[int16]("42")
    fmt.Println(v, err) // 42 <nil>

    // Must 系列：自動 TrimSpace，失敗回傳零值
    fmt.Println(e2strconv.MustParseInt(" 100 "))    // 100
    fmt.Println(e2strconv.MustParseInt16("300"))    // 300
    fmt.Println(e2strconv.MustParseInt64("ff", 16, 64)) // 255
    fmt.Println(e2strconv.MustParseUint("10", 10, 64))   // 10
    fmt.Println(e2strconv.MustParseBool("true"))    // true
    fmt.Println(e2strconv.MustParseFloat("3.14"))  // 3.14
    fmt.Println(e2strconv.MustParseFloat([]byte("2.5"))) // 2.5
    fmt.Println(e2strconv.MustParseInt("abc"))      // 0（失敗不 panic，回傳零值）

    // Unix 時間字串
    t := e2strconv.MustParseStringUnixTime("1700000000")
    fmt.Println(t.Unix()) // 1700000000
}
```

## 注意事項 / Notes

- `MustParseInt`/`MustParseInt16`/`MustParseBool` 等「Must」函式**不會** panic，只是忽略錯誤回傳零值；唯一例外是 `MustParseFloat`，解析失敗會 panic。
- 所有函式皆先 `strings.TrimSpace`。
- `MustParseStringUnixTime` 只取前 10 字元為秒數，超過部分直接當奈秒（非小數點語意）。
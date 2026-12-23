# e2unit

位元組單位：SI / IEC 常數、位元組數轉人類可讀字串、字串解析回位元組數。

Byte units: SI/IEC constants, human-readable formatting of byte sizes, and parsing size strings back to bytes.

## 安裝 / Installation

```bash
go get github.com/e2u/e2util/e2unit
```

## 功能 / Features

### 常數 / Constants

- SI 進制（1000 倍）：`IByte`、`KByte`、`MByte`、`GByte`、`TByte`、`PByte`、`EByte`
- IEC 進制（1024 倍）：`Byte`（1）、`KiByte`、`MiByte`、`GiByte`、`TiByte`、`PiByte`、`EiByte`

### 函式 / Functions

- `Bytes(s uint64) string`：SI 人類可讀字串，例如 `Bytes(82854982)` → `"83MB"`。
- `IBytes(s uint64) string`：IEC 人類可讀字串，例如 `IBytes(82854982)` → `"79MiB"`。
- `ParseBytes(s string) (uint64, error)`：解析大小字串，例如 `ParseBytes("42MB")` → `42000000`、`ParseBytes("42mib")` → `44040192`。

## 用法 / Usage

```go
package main

import (
    "fmt"

    "github.com/e2u/e2util/e2unit"
)

func main() {
    fmt.Println(e2unit.Bytes(82854982))    // 83MB
    fmt.Println(e2unit.IBytes(82854982))   // 79MiB

    fmt.Println(1 * e2unit.MByte)          // 1000000（SI）
    fmt.Println(1 * e2unit.MiByte)         // 1048576（IEC）

    n, err := e2unit.ParseBytes("42MB")
    fmt.Println(n, err) // 42000000 <nil>

    n, err = e2unit.ParseBytes("42MiB")
    fmt.Println(n, err) // 44040192 <nil>
}
```

## 注意事項 / Notes

- 常數為**無型別整數常數**（untyped），可直接參與算術或以 `uint64` 使用。
- `ParseBytes` 大小寫不敏感（`42mib` 亦可）；無法解析的字串回傳錯誤。
- SI 與 IEC 系列含義不同：`KByte = 1000`，`KiByte = 1024`，勿混用。

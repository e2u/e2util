# e2struct

以反射「預處理」結構體：修剪所有字串欄位的空白，並把 nil 的指標欄位（struct 指標）自動初始化，可遞迴處理巢狀結構。

Reflection-based struct preparation: trims whitespace in all string fields and initializes nil struct-pointer fields, recursively.

## 安裝 / Installation

```bash
go get github.com/e2u/e2util/e2struct
```

## 功能 / Features

- `PrepareStruct(v any)`：接受**指向 struct 的指標**（如 `*MyStruct`），對其執行：
  1. 所有 `string` 欄位做 `strings.TrimSpace`；
  2. 指標型 struct 欄位若為 `nil`，自動 `new` 一個零值實例；
  3. 巢狀 struct（值或指標）遞迴同樣處理。

  Takes a pointer to a struct, trims whitespace in string fields, allocates nil struct-pointer fields, and recurses into nested structs.

## 用法 / Usage

```go
package main

import (
    "fmt"

    "github.com/e2u/e2util/e2struct"
)

type Inner struct {
    Name string
}

type Outer struct {
    Title string
    Tag   string
    Meta  *Inner
}

func main() {
    o := &Outer{
        Title: "  hello world  ",
        Tag:   "\tabc\n",
        Meta:  nil,
    }

    e2struct.PrepareStruct(o)

    fmt.Printf("%q %q %+v\n", o.Title, o.Tag, o.Meta)
    // "hello world" "abc" &{Name:}
}
```

## 注意事項 / Notes

- 必須傳入**非 nil 的 struct 指標**；傳一般值、nil 或非 struct 指標時函式直接返回、不做任何事。
- 只處理 `string` 欄位與 struct（指標）欄位；其他型別不受影響。
- 因使用反射寫入欄位，欄位必須是**可導出（exported）**的才會被處理。

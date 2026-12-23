# e2regexp

把正則的具名捕獲羣（named capture groups）直接轉成 `e2map.Map`。

Converts a regexp's named capture groups into an `e2map.Map`.

## 安裝 / Installation

```bash
go get github.com/e2u/e2util/e2regexp
```

## 功能 / Features

- `NamedFindStringSubmatch(s string, r *regexp.Regexp) (e2map.Map, bool)`：比對字串 `s`，成功時回傳以「羣組名 → 匹配字串」組成的 `e2map.Map` 與 `true`；失敗回傳空 Map 與 `false`。

  Matches `s` against `r`; on success returns a map of group-name to matched substring.

## 用法 / Usage

```go
package main

import (
    "fmt"
    "regexp"

    "github.com/e2u/e2util/e2regexp"
)

func main() {
    phone := "202-555-0147"
    phoneRE := regexp.MustCompile(`(?P<area>\d{3})-(?P<exchange>\d{3})-(?P<line>\d{4})$`)

    groups, ok := e2regexp.NamedFindStringSubmatch(phone, phoneRE)
    if ok {
        area, _ := groups.DefaultString("area", "")
        exchange, _ := groups.DefaultString("exchange", "")
        line, _ := groups.DefaultString("line", "")
        fmt.Println(area, exchange, line) // 202 555 0147
    }

    _, ok = e2regexp.NamedFindStringSubmatch("not-a-phone", phoneRE)
    fmt.Println(ok) // false
}
```

## 注意事項 / Notes

- 傳入的 `*regexp.Regexp` 需含具名羣組（`(?P<name>...)`），否則 Map 的鍵會是空字串（整個比對對應到 `SubexpNames()` 第 0 項的 `""`）。
- 未參與匹配的可選羣組值為空字串。
- 回傳值可直接用 `e2map.Map` 的方法（`Get`、`DefaultString` 等）取值。
# e2json

JSON 輔助函數，以及能接受數字或字串的寬鬆型別（Flex*）。

JSON helpers plus flexible types that accept numbers or strings.

## 安裝 / Installation

```bash
go get github.com/e2u/e2util/e2json
```

## 功能 / Features

- **序列化 / Marshal**：
  - `MustToJSONByte(v, indent ...bool) []byte`（傳 `true` 縮排 4 空格）
  - `MustToJSONString(v, indent ...bool) string`
  - `MustToJSONPString(v, callback ...string) string`（JSONP，未給 callback 時輸出 `callback(...)`）
  - `MustToSecureJSONString(v, prefix ...string) string`（未給 prefix 時加 `while(1);` 防 JSON 劫持）
  - `MustIndentJSONByte` / `MustIndentJSONString`（把已有序列化字串重新縮排）
  - `FSprintf(w, v, indent ...bool)`、`Println(v, indent ...bool)`
- **反序列化 / Unmarshal**：`MustFromJSONByte`、`MustFromJSONString`、`MustFromReader`
- **日期 / Date**：`NowDate()`、`ParseDate(string)`；`Date` 實現 `json.Marshaler/Unmarshaler`，格式由套件變數 `e2json.DateFormat` 控制（預設 `2006-01-02`），方法有 `SetTime`、`Time`、`String`
- **寬鬆欄位 / Flex types**（同時接受 JSON number、字串、`null`；`Valid` 表示是否成功解析）：
  - `FlexInt64` — 字串數字也可，如 `"42"`
  - `FlexFloat64` — 如 `"3.14"`
  - `FlexBool` — 接受 `true/false`、`"true"`、`"1"`、`"YES"`、`"Y"` 等
  - `FlexDecimal` — 精確小數（`github.com/shopspring/decimal`），接受 `"13.5600"`、`""`、`null`、number
  - 各自提供 `Value() (T, bool)` 與 `MarshalJSON`/`UnmarshalJSON`

## 用法 / Usage

序列化／反序列化：

```go
import "github.com/e2u/e2util/e2json"

s := e2json.MustToJSONString(map[string]any{"ok": true})
s2 := e2json.MustToJSONString(map[string]any{"ok": true}, true) // 縮排
pretty := e2json.MustIndentJSONString(s)

var m map[string]any
_ = e2json.MustFromJSONString(s, &m)
```

日期（改格式先設 `e2json.DateFormat`）：

```go
import "github.com/e2u/e2util/e2json"

e2json.DateFormat = "2006-01-02 15:04:05"
d := e2json.NowDate()               // 現在日期
d2 := e2json.ParseDate("2024-01-02 08:00:00")
println(d.String())                 // e.g. 2025-06-01 12:30:00
```

寬鬆欄位（數字或字串都喫）：

```go
import (
    "encoding/json"
    "fmt"

    "github.com/e2u/e2util/e2json"
)

type Row struct {
    N e2json.FlexInt64   `json:"n"`
    B e2json.FlexBool    `json:"b"`
}

var row Row
_ = json.Unmarshal([]byte(`{"n":"42","b":"YES"}`), &row)
n, ok := row.N.Value() // 42, true
b, _ := row.B.Value()  // true
fmt.Println(n, b)
```

## 注意事項 / Notes

- `MustToJSON*` 系列序列化失敗時回傳 nil／空字串並記錄 logrus 錯誤，不會 panic；`MustFrom*` 系列回傳 error。
- `Flex*` 遇到無法解析的值（如 `{"n":"abc"}`）時 `Valid` 為 false、值為零值。
- `FlexDecimal` 依賴 `github.com/shopspring/decimal`。

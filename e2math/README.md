# e2math

浮點數四捨五入到指定小數位。

Rounds a float64 to a fixed number of decimal places.

## 安裝 / Installation

```bash
go get github.com/e2u/e2util/e2math
```

## 功能 / Features

- `RoundToDecimal(value float64, places int) float64`：把 `value` 四捨五入到 `places` 位小數。先乘以 `10^places`、`math.Round` 再除回，實作上與 `math.Round` 一致（ halves 取遠離零方向，即 `Round` 的「四捨五入」）。

  Multiplies by `10^places`, rounds with `math.Round`, then divides back.

## 用法 / Usage

```go
package main

import (
    "fmt"

    "github.com/e2u/e2util/e2math"
)

func main() {
    fmt.Println(e2math.RoundToDecimal(3.14159, 2))    // 3.14
    fmt.Println(e2math.RoundToDecimal(3.14159, 0))    // 3
    fmt.Println(e2math.RoundToDecimal(-2.675, 2))     // -2.68
    fmt.Println(e2math.RoundToDecimal(123.456, -1))   // 120（places 可為負）
}
```

## 注意事項 / Notes

- 底層是 `float64` 運算，仍有浮點誤差；需要精確計算（例如金額）請改用 `e2big`（`shopspring/decimal`）。
- `places` 為 0 時取整數；為負數時對十位以上取整（例如 `-1` 代表四捨五入到十位）。

# e2time

`time.Time` 的小工具：免錯誤解析、取今日零點、加天數、取指標、隨機睡眠。

Small helpers for `time.Time`: error-free parsing, today at midnight, day arithmetic, pointer wrapping, and random sleep.

## 安裝 / Installation

```bash
go get github.com/e2u/e2util/e2time
```

## 功能 / Features

- `MustParse(format, value string) time.Time`：解析時間字串；失敗不 panic、回傳零值 `time.Time{}`。
- `ToDay() time.Time`：今天零點（去掉時分秒，格式 `2006-01-02` 再解析）。
- `AddDay(t time.Time, days int) time.Time`：加（或減，傳負數）天數，實作為 `t.Add(24h * days)`。
- `TimePointer(t time.Time) *time.Time`：回傳值指標，方便給 `*time.Time` 欄位賦值。
- `SleepRandom(min, max time.Duration) time.Duration`：隨機睡眠 `min`～`max` 之間，回傳實際睡眠時長。

## 用法 / Usage

```go
package main

import (
    "fmt"

    "github.com/e2u/e2util/e2time"
)

func main() {
    // 解析失敗回傳零值，不會 panic
    t := e2time.MustParse("2006-01-02", "2024-05-21")
    fmt.Println(t.Year(), t.Month(), t.Day()) // 2024 5 21

    bad := e2time.MustParse("2006-01-02", "not-a-date")
    fmt.Println(bad.IsZero()) // true

    // 今天零點
    fmt.Println(e2time.ToDay().Format("2006-01-02 15:04:05")) // 今天 00:00:00

    // 加 / 減天數
    fmt.Println(e2time.AddDay(t, 10).Format("2006-01-02")) // 2024-05-31
    fmt.Println(e2time.AddDay(t, -1).Format("2006-01-02")) // 2024-05-20

    // 取指標
    tp := e2time.TimePointer(t)
    fmt.Println(tp.Year()) // 2024

    // 隨機睡眠（此處略，會真的睡）
    // d := e2time.SleepRandom(10*time.Millisecond, 50*time.Millisecond)
    // fmt.Println(d)
}
```

## 注意事項 / Notes

- `MustParse` 的「Must」語意是**不拋錯誤、回傳零值**，而非 panic。
- `ToDay()` 依賴本地時區的 `time.Now()`；`AddDay` 以固定 24 小時計算，跨 DST（日光節約時間）時可能有小時數偏差。
- `SleepRandom` 會阻塞當前 goroutine，適合做請求抖動（jitter）。
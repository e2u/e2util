# e2logrus

以設定檔建立 logrus Logger：JSON／text、輪轉檔、序號 Hook。

Build a logrus Logger from config: JSON/text, rotating files, sequence hook.

## 安裝 / Installation

```bash
go get github.com/e2u/e2util/e2logrus
```

## 功能 / Features

- **`NewLogger(cfg *Config) *logrus.Logger`**：依設定建立 logger，自動掛上 `SeqHook`
  - `Output`：`stdout`／`stderr`，或 `file:///opt/logs/log.%Y%m%d`（strftime 格式）；file 模式用 file-rotatelogs 輪轉，自動建日誌目錄並維護 `*-current` 連結檔
  - `Level`：`trace`/`debug`/`info`/`warn`/`error`（無法解析時預設 info）
  - `Format`：`json` 或 `text`
  - `MaxAge`（保留天數，預設 365）、`RotationTime`（分割秒數，預設 86400）
  - text 選項：`DisableColor`、`DisableQuote`、`DisableFullTimestamp`、`DisableQuoteEmptyFields`、`DisablePadLevelText`、`EnvironmentOverrideColors`
  - json 選項：`PrettyPrint`、`DisableHTMLEscape`、`DataKey`（WithField 的欄位包裹鍵名，預設 `fields`）
  - 通用：`DisableReportCaller`；`Writer` 可直接注入 io.Writer（不走 mapstructure）
- **`CloneLogrus(orig *logrus.Logger) *logrus.Logger`**：複製 formatter、output、caller 設定與 level
- **`SeqHook`**：每條日誌加 `seq` 欄位（全域遞增，hex 格式 `0x%016x`），方便追蹤同一請求的多條日誌

## 用法 / Usage

stdout + JSON：

```go
import "github.com/e2u/e2util/e2logrus"

log := e2logrus.NewLogger(&e2logrus.Config{
    Output: "stdout",
    Level:  "info",
    Format: "json",
})
log.WithField("user_id", "u1").Info("started")
// {"level":"info","msg":"started","fields":{"user_id":"u1"},"seq":"0x0000000000000002",...}
```

檔案輪轉（每日一切、保留 30 天、text 格式）：

```go
log := e2logrus.NewLogger(&e2logrus.Config{
    Output:       "file:///var/log/myapp/app.%Y%m%d",
    Level:        "debug",
    Format:       "text",
    MaxAge:       30,
    RotationTime: 86400,
    DisableColor: true,
})
```

複製既有 logger（例如加新 formatter）：

```go
import "github.com/e2u/e2util/e2logrus"

newLog := e2logrus.CloneLogrus(oldLogger)
```

## 注意事項 / Notes

- `NewLogger` 建立時會輸出 trace/debug/info/warn/error 各一行「active ... level」訊息，用於驗證級別生效。
- 已掛 `SeqHook`，無法用 Config 關閉；`seq` 計數器為 process 內全域。
- file 模式會 `MkdirAll` 日誌目錄；目錄不可寫時輪轉初始化會 `log.Fatal`。
- 依賴 `github.com/sirupsen/logrus` 與 `github.com/lestrrat-go/file-rotatelogs`。

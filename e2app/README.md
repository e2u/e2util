# e2app

載入 TOML／環境變數／命令列，組出帶 DB、快取、HTTP、日誌的應用 `Context`。

Loads TOML, env, and flags into an application `Context` with DB, cache, HTTP, and logger.

## 安裝 / Installation

```bash
go get github.com/e2u/e2util/e2app
```

## 功能 / Features

- **設定來源 / Config sources**：`--config` 檔、`embed.FS`（如 `dev.toml`）、`.`／`./etc`／`./conf`／`./config`／`./cfg` 預設路徑（按 `env` 揀檔名 `<env>.toml`）
- **命令列／環境變數 / Flags & env**：`--config`、`--env`（或 `ENV`）、`--log-level`（或 `LOG_LEVEL`）、`--app-name`（或 `APP_NAME`），基於 `pflag` + `viper`
- **組件 / Wiring**：`e2db`（`Context.DB`）、`e2cache`（`Context.Cache`，未配置時用 fake）、`e2http.Config`（`Context.Http`）、`e2logrus`（全局 logger）
- **AppConfig**：`Name` + `ExtraProps`，連 `Get`／`GetString`／`GetInt`／`GetFloat`／`GetBool`／`GetStringSlice`／`GetStringMap`／`GetBytesFromBase64`
- **擴充設定 / Extended config**：`Context.ExtendedConfig(any)` 把 TOML 再 unmarshal 到你自己的 struct
- **單例 / Singleton**：`New` 用 `sync.Once`，重複呼叫回同一個 `*Context`

## 用法 / Usage

```go
package main

import (
    "context"
    "embed"
    "fmt"

    "github.com/e2u/e2util/e2app"
)

//go:embed *.toml
var cfgFS embed.FS

type MyConfig struct {
    SMTP struct {
        Host string `mapstructure:"host"`
        Port int    `mapstructure:"port"`
    } `mapstructure:"smtp"`
}

func main() {
    // 參數任意順序：context.Context、embed.FS etc.；sync.Once 保證只建一次
    app := e2app.New(context.Background(), cfgFS)

    fmt.Println(app.Env)          // dev / test / prod（--env 或 ENV）
    fmt.Println(app.App.Name)     // [app].name 或 --app-name
    app.App.GetString("title")    // [app] 底層自訂字串欄位，不存在時回 ""
    app.App.GetInt("max_retries") // 型別不符回 0
    app.App.GetBool("debug")
    app.App.GetStringSlice("tags")
    app.App.GetStringMap("settings")  // 對應 [app.settings]
    app.App.GetBytesFromBase64("secret_key") // base64 解碼失敗回 nil

    // 自建結構接收額外 TOML 區段
    var my MyConfig
    if err := app.ExtendedConfig(&my); err != nil {
        panic(err)
    }

    if app.DB != nil { /* *e2db.Connect */ }
    if app.Cache != nil { /* *e2cache.Connect */ }
    if app.Http != nil { /* *e2http.Config：Address、Port */ }
}
```

命令列／環境變數例子 / Flags and env examples:

```bash
# 指定設定檔同環境
./myapp --config /etc/myapp/prod.toml
ENV=prod LOG_LEVEL=info APP_NAME="my-app" ./myapp

# 印出 embed.FS 內容（debug 用）
e2app.DebugFS(cfgFS, ".")
```

## 注意事項 / Notes

- 需要 `[orm]` 先會建 `Context.DB`；Postgres 不可用時 `New` 會 `logrus.Fatal` 直接退出。
- `[cache].enable = false` 時自動改用 fake cache，`Context.Cache` 不會是 nil。
- 找不到任何設定檔會 `logrus.Fatal`；測試環境請提供 embed FS 或 `--config`。
- `New` 是進程級單例（`sync.Once`）；以不同參數重複調用不會重新載入。
- Postgres 不可用時，依賴資料庫的測試會 skip。

Tests that need Postgres skip when it is unavailable.

## 相關 / Related

認證模組見 [`e2auth.Mount`](../e2auth)：將 `e2app` 的 DB 與 `secret_key` 交給 `e2gin` 引擎。

For login/register, see [`e2auth.Mount`](../e2auth) — it takes this `Context` and an `e2gin` engine.

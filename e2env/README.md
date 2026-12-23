# e2env Documentation

## 項目概覽 / Project Overview

`e2env` 是 `e2util` 工具庫中的一個子包，用於從環境變量或命令行參數中獲取配置值。它支持字符串、布林值和整數類型的參數，優先從環境變量中取值，若無則從命令行參數取值，並提供默認值。此包適用於需要靈活配置管理的應用場景，例如服務啟動參數或環境設置。

`e2env` is a sub-package of the `e2util` library, designed to retrieve configuration values from environment variables or command-line flags. It supports string, boolean, and integer parameter types, prioritizing environment variables over command-line flags, with fallback to default values. This package is suitable for applications requiring flexible configuration management, such as service startup parameters or environment settings.

---

## 使用方法 / Usage

### 1. 獲取字符串參數 / Retrieving a String Parameter

Use `EnvStringVar` to retrieve a string parameter from environment variables or command-line flags.

```go
package main

import (
"flag"
"fmt"
"github.com/e2u/e2util/e2env"
)

func main() {
var param string
// Retrieve a string parameter (e.g., PARAM_NAME env var or --param-name flag)
e2env.EnvStringVar(&param, "param-name", "default", "Parameter name for the application")
flag.Parse()
fmt.Println("Parameter:", param)
}
```

### 2. 獲取布林值參數 / Retrieving a Boolean Parameter

Use `EnvBoolVar` to retrieve a boolean parameter from environment variables or command-line flags.

```go
package main

import (
"flag"
"fmt"
"github.com/e2u/e2util/e2env"
)

func main() {
var debug bool
// Retrieve a boolean parameter (e.g., DEBUG env var or --debug flag)
e2env.EnvBoolVar(&debug, "debug", false, "Enable debug mode")
flag.Parse()
fmt.Println("Debug mode:", debug)
}
```

### 3. 獲取整數參數 / Retrieving an Integer Parameter

Use `EnvIntVar` to retrieve an integer parameter from environment variables or command-line flags.

```go
package main

import (
"flag"
"fmt"
"github.com/e2u/e2util/e2env"
)

func main() {
var port int
// Retrieve an integer parameter (e.g., PORT env var or --port flag)
e2env.EnvIntVar(&port, "port", 8080, "Port number for the server")
flag.Parse()
fmt.Println("Port:", port)
}
```

---

## 安裝步驟 / Installation Steps

1. **確保 Go 環境 / Ensure Go Environment**：確認已安裝 Go（建議 1.16 或以上版本）。Confirm Go (1.16 or higher recommended) is installed.
2. **下載項目 / Download the Package**：在終端運行以下命令 / run in your terminal:

   ```bash
   go get -u github.com/e2u/e2util/e2env
   ```

3. **驗證安裝 / Verify Installation**：導入 `github.com/e2u/e2util/e2env` 後運行 `go build` 或 `go run`，無錯誤即安裝成功。Import the package and run `go build` or `go run`; success means it is installed.

---

## 功能描述 / Features

- **環境變量優先**：優先從環境變量中獲取參數值，若無則從命令行參數取值。
- **多類型支持**：支持字符串（`EnvStringVar`）、布林值（`EnvBoolVar`）和整數（`EnvIntVar`）參數。
- **鍵名轉換**：命令行參數中的 `-` 自動轉換為環境變量中的 `_`（例如 `param-name` 對應 `PARAM_NAME`）。
- **默認值支持**：提供默認值，當環境變量和命令行參數均未設置時使用。
- **使用簡單**：與 `flag` 包集成，需在程序中調用 `flag.Parse()` 完成參數解析。

- **Environment Variable Priority**: Prioritizes environment variables for parameter values, falling back to command-line flags if not set.
- **Multi-Type Support**: Supports string (`EnvStringVar`), boolean (`EnvBoolVar`), and integer (`EnvIntVar`) parameters.
- **Key Conversion**: Converts `-` in command-line flags to `_` in environment variables (e.g., `param-name` maps to `PARAM_NAME`).
- **Default Value Support**: Provides default values when neither environment variables nor command-line flags are set.
- **Simple Usage**: Integrates with the `flag` package, requiring a call to `flag.Parse()` to parse parameters.

---

## 注意事項 / Notes

- **必須調用 `flag.Parse()`**：若未調用，flag 值不會被解析，環境變量以外的來源不生效。`flag.Parse()` must be called by the caller, otherwise command-line values are never applied.
- **優先級**：環境變量存在且非空（且能成功解析）時直接採用，優先於命令行參數與默認值。Precedence: non-empty, parseable env var wins over flag and default.
- **解析失敗回退**：環境變量解析失敗時（例如 `PORT=abc` 傳給 `EnvIntVar`）會跳過環境變量，改用 flag/默認值，不會報錯。Unparsable env values silently fall back to flag/default rather than erroring.
- **usage 字符串自動增強**：註冊 flag 時 usage 會自動前置 `ENV_KEY=default值 ,原始usage`，`-h` 時可 seeing 環境變量名。The registered flag usage is prefixed with `ENV_KEY=default`, so `-h` reveals the env var name.
- **鍵名規則**：key 中的 `-` 轉為 `_` 並全部大寫後作爲環境變量名（`param-name` → `PARAM_NAME`）；同一 key 重複調用時復用已註冊的 flag，不會 panic。Keys are uppercased with `-` → `_` for the env var name; repeated registration of the same key reuses the existing flag.
- **返回值**：三個函數都會同時寫入指針並返回讀到的值，可任選其一使用。Each function both sets the pointer and returns the resolved value.

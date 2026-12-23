# e2webdriver

下載並安裝對應作業系統的 ChromeDriver：查最新版本、下載 zip、解壓並回傳執行檔路徑。

Downloads and installs the platform-matching ChromeDriver: resolve latest version, fetch the zip, unzip, and return the binary path.

不是 Selenium 會話封裝；只負責取得可執行檔路徑。

This is not a Selenium session wrapper; it only installs the binary.

## 安裝 / Installation

```bash
go get github.com/e2u/e2util/e2webdriver
```

## 功能 / Features

- **Install(ctx context.Context, binDir ...string) (string, error)** — 唯一的導出函式
  - `binDir` 可選；未指定時裝到 `os.TempDir()`
  - 已存在時直接回傳路徑（跳過下載）
  - 版本來源：`https://chromedriver.storage.googleapis.com/LATEST_RELEASE`，再經 Google Storage API 找出下載連結
  - 支援平臺：`darwin/amd64`、`darwin/arm64`、`linux/amd64`、`windows/386`、`windows/amd64`（其他組合回錯）

## 用法 / Usage

```go
package main

import (
    "context"
    "fmt"
    "log"

    "github.com/e2u/e2util/e2webdriver"
)

func main() {
    ctx := context.Background()

    // 裝到自訂目錄；省略參數則用系統暫存目錄
    path, err := e2webdriver.Install(ctx, "/usr/local/bin")
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println("chromedriver:", path)

    // 之後可把 path 交給 Selenium 的 chromedriver.NewServer / 或直接用 os/exec 啟動
}
```

搭配 Selenium 使用（自行引入 `github.com/tebeka/selenium` 之類套件）：

```go
import (
    "github.com/tebeka/selenium"
)

// svc, _ := selenium.NewChromeDriverService(path, 9515)
// defer svc.Stop()
```

## 注意事項 / Notes

- 需要網路連線（下載 chromedriver zip 與查詢版本 API）。
- 回傳路徑形如 `<binDir>/<chromedriver_<platform>.zip 去掉 .zip>/chromedriver`；Windows 為 `chromedriver.exe`。
- `linux/arm64` 等平臺未支援，`Install` 會回 `os ... arch ... not supported`。
- 測試下載案例需先設定環境變數：`E2UTIL_WEBDRIVER_TEST=1 go test ./e2webdriver`。

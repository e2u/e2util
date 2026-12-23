# e2io

讀取 Reader／檔案的 Must 輔助，以及 fsnotify 目錄監看（含 debounce）。

Must-style readers plus fsnotify directory watching with debounce.

## 安裝 / Installation

```bash
go get github.com/e2u/e2util/e2io
```

## 功能 / Features

- **讀取 / Read**（失敗時不 panic，回傳空值／已讀內容；名字保留 Must 系列慣例）：
  - `MustReadAll(r io.Reader) []byte`
  - `MustReadAllAsString(r io.Reader) string`
  - `MustReadAllAndClose(r io.ReadCloser) []byte`（讀完自動 Close）
  - `MustReadAllAsStringAndClose(r io.ReadCloser) string`
  - `MustReadFile(filename string) []byte`
- **監看 / Watch**：
  - `WatchDir(path string, callback func(string, fsnotify.Event))`
  - 遞迴加入 `path` 下所有子目錄；收到新目錄時自動加入監看
  - 只處理 `Create/Write/Remove/Rename` 事件，500ms debounce（同檔短時間多次變更只回調一次）
  - 自動忽略 `~` 結尾的暫存檔
  - 函數為阻塞迴圈，須在 goroutine 中呼叫

## 用法 / Usage

讀取：

```go
import (
    "os"
    "strings"

    "github.com/e2u/e2util/e2io"
)

b := e2io.MustReadAll(strings.NewReader("hello"))
s := e2io.MustReadAllAsString(strings.NewReader("hello"))

f, _ := os.Open("data.bin")
defer f.Close()
b2 := e2io.MustReadAllAndClose(f) // 讀完即 Close

data := e2io.MustReadFile("config.toml")
```

監看目錄（於 goroutine 中）：

```go
import (
    "fmt"

    "github.com/e2u/e2util/e2io"
    "github.com/fsnotify/fsnotify"
)

go e2io.WatchDir("./conf.d", func(name string, ev fsnotify.Event) {
    fmt.Println("changed:", name, ev.Op)
})

select {} // 保持程式存活
```

## 注意事項 / Notes

- `WatchDir` 的回調第一個參數是 debounce key（檔名＋事件名組合），非純路徑。
- 依賴 `github.com/fsnotify/fsnotify`（已由本 module 的 go.mod 管理）。
- 讀取函數在錯誤時回傳 nil/空值而非 panic；需要錯誤處理請直接用 `io.ReadAll`/`os.ReadFile`。

# resp

標準化 gin JSON 回應：統一的業務錯誤碼、成功/錯誤輸出函式，並相容 react-admin（`ra-data-json-server`）格式。

Standardized JSON responses for gin with unified business error codes, plus react-admin (`ra-data-json-server`) compatibility.

## 安裝 / Installation

```bash
go get github.com/e2u/e2util/e2gin/resp
```

## 功能 / Features

- **成功碼 / Success codes**：`Success`(10000)、`Accepted`、`Created`、`NoContent`
- **錯誤碼 / Error codes**：`BadRequest`(90000)、`Unauthorized`、`Forbidden`、`NotFound`、`ServerError`、`MethodNotAllowed`、`NotAcceptable`、`NotImplemented`、`BadGateway`、`Conflict`、`UnprocessableEntity`
- **輸出函式 / Writers**：
  - `SuccessWithJSON(c *gin.Context, code int, data any)`：`gin.H` 會與 `{code, message}` 合併平鋪輸出，其他資料包在 `data` 欄位。
  - `AboutWithJSON(c *gin.Context, code int, detail any)`：輸出 `{code, message, detail}` 並 `AbortWithStatusJSON`；`detail` 可為 `error`、`string` 或其他型別。
- **react-admin 相容**：請求帶 `X-Api-Consumer: ra-data-json` 標頭時，直接輸出原始資料，陣列資料自動設定 `X-Total-Count` 標頭。
- **型別 / Types**：`StatusMessage`（碼表結構）、`ErrorResponse`（`{code, message, detail}`）。
- **常數 / Constants**：`ConsumerHeader = "X-Api-Consumer"`、`ConsumerTypeRADataJSON = "ra-data-json"`。

每個業務碼都對應一個 HTTP 狀態碼（如 `Success` → 200、`NotFound` → 404、`BadRequest` → 400）。

## 用法 / Usage

```go
package main

import (
    "github.com/e2u/e2util/e2gin/resp"
    "github.com/gin-gonic/gin"
)

func main() {
    eng := gin.New()

    eng.GET("/ok", func(c *gin.Context) {
        // 平鋪合併：{"code":10000,"message":"success","key":"value"}
        resp.SuccessWithJSON(c, resp.Success, gin.H{"key": "value"})
    })

    eng.GET("/list", func(c *gin.Context) {
        // 包在 data 欄位：{"code":10000,"message":"success","data":[...]}
        resp.SuccessWithJSON(c, resp.Success, []int{1, 2, 3})
    })

    eng.GET("/missing", func(c *gin.Context) {
        // HTTP 404 + {"code":90003,"message":"not_found","detail":"resource not found"}
        resp.AboutWithJSON(c, resp.NotFound, "resource not found")
    })

    _ = eng.Run(":8080")
}
```

單元測試中的寫法：

```go
import (
    "net/http/httptest"
    "testing"

    "github.com/e2u/e2util/e2gin/resp"
    "github.com/gin-gonic/gin"
)

func TestResp(t *testing.T) {
    w := httptest.NewRecorder()
    c, _ := gin.CreateTestContext(w)
    resp.AboutWithJSON(c, resp.BadRequest, "invalid input")
    // w.Code == http.StatusBadRequest
}
```

## 注意事項 / Notes

- `AboutWithJSON` 會呼叫 `c.AbortWithStatusJSON`，之後的中間件/handler 不會再執行；`SuccessWithJSON` 不會 Abort。
- react-admin 模式下錯誤回應也會 `Abort`，且回應主體是原始資料而非 `{code, message}` 結構。
- 未對映的業務碼（不在內建碼表中）會以 `Forbidden` + `forbidden` 處理。
# e2gin

`e2gin` 是 `e2util` 的 Web 框架增強包，基於 [Gin](https://github.com/gin-gonic/gin) 提供了一套完整的 Web 應用開發工具，支持 SPA/非 SPA 應用、靜態文件服務、動態模板渲染等功能。

`e2gin` is a Gin-based web helper: SPA or multi-page static files, HTML template hot reload, health/pprof, gzip, and structured JSON responses. Subpackages: `component` (pagination), `middlewares`, `req`, `resp`.

---

## 安裝 / Installation

```bash
go get github.com/e2u/e2util/e2gin
```

---

## 快速開始 / Quick start

### 基礎用法 / Basic usage

```go
package main

import (
    "github.com/e2u/e2util/e2gin"
    "embed"
)

//go:embed static/*
var staticFS embed.FS

func main() {
    opt := &e2gin.Option{
        StaticFiles: []*e2gin.StaticFiles{
            {
                FS:       staticFS,
                HttpPath: "/",
            },
        },
    }

    eng := e2gin.DefaultEngine(opt)
    e2gin.StartAndStopHttp(eng, "0.0.0.0", 8080, func() {})
}
```

---

## 核心功能 / Features

### 1. 靜態文件服務 / Static files

支持 SPA（單頁應用）和非 SPA 應用的路由處理：

| 場景 | 請求路徑 | 存在文件 | 返回內容 |
|------|----------|----------|----------|
| **SPA** | `/login` | `index.html` | `index.html`（前端路由處理） |
| **非 SPA** | `/login` | `login.html` | `login.html`（獨立頁面） |
| **混合** | `/about` | `about.html` | `about.html`（優先） |
| **混合** | `/dashboard` | 無，但 `index.html` 存在 | `index.html`（SPA 回退） |

```go
opt := &e2gin.Option{
    StaticFiles: []*e2gin.StaticFiles{
        // 根路徑靜態文件
        {
            FS:        webFS,       // 嵌入的靜態文件
            HttpPath:  "/",         // HTTP 路徑
            LocalPath: "./static",  // 開發模式熱重載路徑
        },
        // 子路徑靜態文件
        {
            FS:        assetsFS,
            HttpPath:  "/assets",
        },
    },
}
```

**開發模式熱重載**：當 `gin.Mode() != gin.ReleaseMode` 且設置了 `LocalPath`，文件變更會自動生效，無需重啓服務器。

---

### 2. SPA vs 非 SPA 配置 / SPA vs multi-page

#### SPA 應用（React/Vue/Angular） / SPA apps

```go
// 項目結構：static/index.html (SPA 入口)
opt := &e2gin.Option{
    StaticFiles: []*e2gin.StaticFiles{
        {
            FS:       staticFS,
            HttpPath: "/",
            LocalPath: "./build", // 開發模式熱重載
        },
    },
}
// /login, /dashboard 等路徑都會返回 index.html
```

#### 非 SPA 應用（多頁 HTML） / Multi-page HTML

```go
// 項目結構：
// static/
//   ├── index.html
//   ├── login.html
//   ├── dashboard.html

opt := &e2gin.Option{
    StaticFiles: []*e2gin.StaticFiles{
        {
            FS:       staticFS,
            HttpPath: "/",
            LocalPath: "./static",
        },
    },
}
// /login → login.html
// /dashboard → dashboard.html
// / → index.html
```

#### 混合應用 / Mixed apps

```go
// 部分頁面獨立 HTML，部分使用 SPA
opt := &e2gin.Option{
    StaticFiles: []*e2gin.StaticFiles{
        {
            FS:       staticFS,
            HttpPath: "/",
        },
    },
}
// /login.html → login.html (獨立頁面)
// /app/* → index.html (SPA 路由)
```

---

### 3. 動態模板渲染 / Dynamic templates

支持模板熱重載（開發模式）和 HTML 壓縮：

```go
opt := &e2gin.Option{
    Template: &e2gin.Template{
        FS:       templateFS,
        LocalPath: "./templates", // 開發模式熱重載
        FuncMap: template.FuncMap{
            "upper": strings.ToUpper,
        },
        Option: e2gin.TemplatesOption{
            TrimTags:   true,  // 去除模板標籤空白
            MinifyHTML: true,  // HTML 壓縮
        },
    },
}

eng := e2gin.DefaultEngine(opt)

// 在 handler 中使用
type PageData struct {
    Title string
}

eng.GET("/", func(c *gin.Context) {
    c.HTML(200, "index.html", PageData{Title: "首頁"})
})
```

---

### 4. 配置選項 / Options

```go
type Option struct {
    Root                   string           // URL 根路徑，默認 "/"
    StaticFiles            []*StaticFiles   // 靜態文件配置
    DisabledPprof          bool             // 禁用 Pprof
    PprofPathPrefix        string           // Pprof 路徑前綴
    DisableHealth          bool             // 禁用健康檢查
    DisableRecovery        bool             // 禁用 panic 恢復
    SkipLogPaths           []string         // 跳過日誌記錄的路徑
    HealthPathPrefix       string           // 健康檢查路徑前綴
    Engine                 *gin.Engine      // 自定義 gin 引擎
    NoRouteProxyBackendURL string           // 反向代理後端地址
    DisableGzip            bool             // 禁用 Gzip
    LogrusLogger           *logrus.Logger   // 自定義日誌
    Template               *Template        // 模板配置
}
```

---

### 5. 完整示例 / Full example

```go
package main

import (
    "embed"
    "time"

    "github.com/e2u/e2util/e2gin"
    "github.com/gin-gonic/gin"
    "github.com/sirupsen/logrus"
)

//go:embed web/build/*
var webFS embed.FS

//go:embed templates/*
var templateFS embed.FS

func main() {
    // 設置日誌格式
    logrus.SetFormatter(&logrus.TextFormatter{
        ForceColors:   true,
        FullTimestamp: true,
    })

    opt := &e2gin.Option{
        // 靜態文件：SPA 應用
        StaticFiles: []*e2gin.StaticFiles{
            {
                FS:        webFS,
                HttpPath:  "/",
                LocalPath: "./web/build", // 開發模式熱重載
            },
        },

        // 模板配置
        Template: &e2gin.Template{
            FS:        templateFS,
            LocalPath: "./templates",
            Option: e2gin.TemplatesOption{
                TrimTags:   true,
                MinifyHTML: !gin.IsDebugging(),
            },
        },

        // 健康檢查配置
        HealthPathPrefix: "/__app",

        // Pprof 配置（僅開發模式）
        DisabledPprof: gin.Mode() == gin.ReleaseMode,
        PprofPathPrefix: "/__app",

        // Gzip 壓縮（生產環境啓用）
        DisableGzip: gin.Mode() == gin.DebugMode,
    }

    eng := e2gin.DefaultEngine(opt)

    // API 路由
    api := eng.Group("/api/v1")
    {
        api.GET("/health", func(c *gin.Context) {
            c.JSON(200, gin.H{"status": "ok"})
        })
    }

    // 啓動服務
    e2gin.StartAndStopHttp(eng, "0.0.0.0", 8080, func() {
        logrus.Info("Server shutting down...")
    })
}
```

---

### 6. 其他 API / More APIs

| API | 說明 / Description |
|-----|-------------------|
| `DefaultEngine(opt *Option) *gin.Engine` | 建立帶全部預設功能的引擎 / build the engine with all defaults |
| `StartAndStopHttp(eng, address, port, stop)` | 啟動並監聽退出信號後優雅關閉 / serve and gracefully shut down on signal |
| `StartLambda(eng *gin.Engine)` | 以 AWS Lambda 運行（ginadapter V2）/ run on AWS Lambda via ginadapter V2 |
| `ParseTemplates(templateFs fs.FS, args ...any)` | 獨立解析模板；`args` 可傳 `template.FuncMap` 與 `TemplatesOption` / parse templates standalone |
| `FuncMap template.FuncMap` | 全局自定義模板函數（建引擎前寫入）/ global custom template funcs |
| `NewDynamicHTMLRender(dir string, args ...any) *DynamicHTMLRender` | 從本地目錄載入模板並以 fsnotify 熱重載，實現 `render.HTMLRender`，可 `eng.SetHTMLRender(...)` / hot-reloading HTML renderer |

模板內置函數 / Built-in template functions（另加全局 `FuncMap`）：
`nonce`、`startAt`、`add`、`sub`、`until`、`trueThen`、`falseThen`、`eqThen`、`neThen`、`choose`、`trim`、`map`。

健康檢查默認路徑爲 `HealthPathPrefix + "/_health"`（支持 GET/HEAD）；pprof 開啓時提供 `PprofPathPrefix + "/pprof-info"` 返回 pprof URL 與命令提示。

```go
// AWS Lambda 部署 / deploy on AWS Lambda
eng := e2gin.DefaultEngine(opt)
e2gin.StartLambda(eng)
```

```go
// 自定義模板函數 / custom template functions
e2gin.FuncMap = template.FuncMap{"year": func() int { return time.Now().Year() }}

// 開發模式熱重載渲染器 / hot-reloading render in dev
eng.SetHTMLRender(e2gin.NewDynamicHTMLRender("./templates"))
```

---

## 測試 / Tests

運行包內所有測試：

```bash
go test ./e2gin/...
```

運行特定測試：

```bash
# SPA 路由測試
go test ./e2gin/... -run TestSPA

# 組件測試
go test ./e2gin/component/...
```

---

## 安全特性 / Security

- **路徑遍歷防護**：自動拒絕包含 `..` 的請求路徑
- **空字節注入防護**：拒絕包含空字節的請求
- **安全路徑驗證**：靜態文件路徑使用白名單驗證
- **CSP 安全頭**：內置 Content Security Policy 中間件

```go
// 啓用安全頭
eng.Use(middlewares.DefaultSecurityHeaders())
```

---

## 開發模式 vs 生產模式 / Dev vs release

| 功能 | 開發模式 (`debug`) | 生產模式 (`release`) |
|------|-------------------|---------------------|
| 模板熱重載 | 啓用 | 禁用 |
| 靜態文件熱重載 | 啓用 | 禁用 |
| HTML 壓縮 | 禁用 | 啓用 |
| Gzip 壓縮 | 禁用 | 啓用 |
| 日誌級別 | Debug | Info |

切換模式：

```bash
# 開發模式
gin.SetMode(gin.DebugMode)

# 生產模式
gin.SetMode(gin.ReleaseMode)
```

---

## 依賴 / Dependencies

- [gin-gonic/gin](https://github.com/gin-gonic/gin) - Web 框架
- [sirupsen/logrus](https://github.com/sirupsen/logrus) - 日誌
- [e2u/e2util](https://github.com/e2u/e2util) - 工具包

---

## License

MIT License - see the [LICENSE](../LICENSE) file for details.

---
name: go-toolchain-quirks
description: 本机自构建 go1.27.5（/Users/tk/sdk/go）接受两个非标准 Go 行为，代码必须规避才能在官方工具链编译
type: project
---

# 自构建 Go 工具链的非标准行为

本机 `go`（GOROOT=/Users/tk/sdk/go，go1.27.5，2026-12-04 自构建）比官方 Go 宽松：

1. **标准库含 `uuid` 包**——裸 `import "uuid"` 能编译；官方 Go 无此包。
2. **复合字面值允许 promoted fields**——`S{X: 1}`（X 来自嵌入 struct）能编译；官方 Go 报 "unknown field"。

**Why**: 2026-12 修复中发现：e2auth/e2gin/e2concurrent 曾裸 import "uuid"、e2concurrent 曾用 promoted fields 字面值，`go build` 全绿但官方工具链必挂。gopls/pi-lens LSP 按标准语义会正确标红，**不能只信 go build**。

**How to apply**:
- 一律用 `github.com/google/uuid`（`uuid.New()` = v4），不要裸 `"uuid"`。
- struct literal 赋嵌入字段必须写全：`Result[Out]{Err: e, Trace: Trace{Id: ...}}`。
- 见到 LSP 报 "unknown field"/"cannot find package" 但 go build 通过 → 优先信 LSP，做最小复现验证（/tmp 下建 mini module）。
- staticcheck 需 ≥2026.2.2 (0.8.2) 才支持 go1.27 export data；升级：`go install honnef.co/go/tools/cmd/staticcheck@latest`（GOBIN=/Users/tk/Applications/bin/go）。

**Related**: [[readme-doc-conventions]]
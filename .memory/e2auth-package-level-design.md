---
name: e2auth-package-level-design
description: e2auth 保持包級函式 + 全局 cfg 設計；用戶拒絕過 *Auth 多實例重構（改動太大、e2auth 係可選 module）
type: project
---

# e2auth 維持包級設計，唔做多實例重構

2026-12 曾將 e2auth 全局 `var cfg` + 包級函式重構為 `type Auth` + 91 個方法 + `New()`，**用戶要求還原**：改動太大，而 e2auth 只係 monorepo 入面一個可選 module，唔係所有使用方都用佢。

**Why**: 可選 module 嘅公共 API 越簡單越好；多租戶/多實例需求未证实存在，重構成本（92 個函式、測試改動）同收益不成比例。

**How to apply**:
- e2auth 新功能一律用包級函式 + 全局 `cfg`（`RegisterRouters/Register/Mount` set cfg），唔好引入 receiver 方法或 `New()`。
- 如將來真有多實例需求，先同用戶確認，再細心設計（例如 explicit config struct 參數），唔好默默重構。
- 保留嘅功能改動（CSRF double-submit、通用 OAuth provider、insecureDefaults 告警、remember-me、updateUser 非空語義、schema regex allowlist）全部係包級实现，可作為呢個設計嘅參考範例。

**Related**: [[go-toolchain-quirks]]、[[readme-doc-conventions]]
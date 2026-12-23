---
name: readme-doc-conventions
description: e2util 各 module README 的雙語文體規範與已知文件陷阱（e2awsv2 為 stub、e2auth 為口語粵語風）
type: project
---

# e2util README 文檔規範

每個 module 目錄都有中英雙語 `README.md`，結構固定：
套件簡介（繁中一句 + English 一句）→ `## 安裝 / Installation` → `## 功能 / Features`（條列導出 API）→ `## 用法 / Usage`（可編譯 Go 例子）→ `## 注意事項 / Notes`。

**Why**: 2026-12 文檔補全工作中確認的仓库既有約定；保持一致性方便維護。

**How to apply**:
- 正文用**書面繁體中文**（非口語粵語）＋簡短英文；章节標題「繁中 / English」。
- 代碼塊內用 4 空格縮排（markdownlint MD010 禁 hard tabs）；**例外**：`e2auth/README.md` 原作者使用口語粵語风格（「嘅」「唔」「係」）且代碼塊用 tab，改動該文件時沿用其現有風格，不要「修復」。
- 例子必須與源碼簽名一致，改 API 前先 `go doc -all ./<pkg>` 核對。
- 已知陷阱：`e2awsv2` 是無導出符號的遺留 stub，真正的 AWS SDK v2 輔助在 `e2aws`（+ e2s3/e2dynamodb/e2sqs）；`e2rest` 的 `Delete`/`DeleteMany`/`Get*`/`UpdateMany` 是佔位函式；`e2http.Context.Proxy` 是 no-op；`e2run/groupedcmd` 是空包。
- 簡繁转换可用 `/tmp/zhconv-venv`（zhconv，若存在）做 `zh-hans→zh-hant` 檢查。

**Related**: 測試環境——PostgreSQL 連線字串見仓库根 `README.md`。
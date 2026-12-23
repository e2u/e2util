# e2md5

MD5 hex，以及大檔案「頭 128 + 尾 128 字節」摘要。

MD5 hex, plus a head-128/tail-128 digest for large blobs.

## 安裝 / Installation

```bash
go get github.com/e2u/e2util/e2hash/e2md5
```

## 功能 / Features

- **`MD5HexString(v []byte) string`**：整段資料的 MD5，回傳小寫 hex
- **`HeadTailHex(v []byte) string`**：快速指紋（fingerprint）
  - 資料 ≤1024 字節時等同整段 MD5
  - 資料 >1024 字節時只取「開頭 128 字節＋結尾 128 字節」再算 MD5，適合大檔案快速比對，不需讀完整檔

## 用法 / Usage

```go
import (
    "fmt"

    "github.com/e2u/e2util/e2hash/e2md5"
)

hex := e2md5.MD5HexString([]byte("hello"))
fmt.Println(hex) // 5d41402abc4b2a76b9719d911017c592

// 大檔案快速指紋；≤1024 字節時為整段 MD5
fingerprint := e2md5.HeadTailHex(largeFileBytes)
```

配合 [`e2hash`](../) 的串流函數，可以進一步做到「不讀進記憶體」的大檔案處理。

## 注意事項 / Notes

- `HeadTailHex` 是指紋不是完整摘要：兩份不同資料只要頭尾相同就會得到相同結果，不應用於安全用途（如去重完整性驗證）。
- MD5 本身不適合密碼或數字籤名場景。

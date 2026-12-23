# e2hash

用任意 `hash.Hash` 算 hex 摘要；可用 Reader 串流。MD5 專用見 [`e2md5`](e2md5)。

Hex digest from any `hash.Hash`, including streaming from a Reader. See [`e2md5`](e2md5) for MD5 helpers.

密碼雜湊（bcrypt/argon 等）在 `e2crypto`，不在本套件。

Password hashing lives in `e2crypto`, not here.

## 安裝 / Installation

```bash
go get github.com/e2u/e2util/e2hash
```

## 功能 / Features

- **`HashHex(data []byte, hashFunc func() hash.Hash) string`**：對整段位元組算 hex 摘要，`hashFunc` 可為 `md5.New`、`sha1.New`、`sha256.New`、`sha512.New` 等任何標準構造函數
- **`HashHexReader(r io.Reader, hashFunc func() hash.Hash) (string, error)`**：串流計算，適合大檔案／大回應體，不需要一次讀進記憶體

## 用法 / Usage

```go
import (
    "crypto/sha256"
    "fmt"
    "os"

    "github.com/e2u/e2util/e2hash"
)

// 整段計算
hex := e2hash.HashHex([]byte("hello"), sha256.New)
fmt.Println(hex) // 2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824

// 串流計算（大檔案）
f, err := os.Open("big.iso")
if err != nil {
    panic(err)
}
defer f.Close()
hex2, err := e2hash.HashHexReader(f, sha256.New)
if err != nil {
    panic(err)
}
fmt.Println(hex2)
```

## 注意事項 / Notes

- 回傳值為小寫 hex 字串。
- MD5「頭＋尾」快速摘要、純 MD5 hex 請用子套件 [`e2md5`](e2md5)。

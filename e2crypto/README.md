# e2crypto Documentation

## 項目概覽 / Project Overview

`e2crypto` 是 `e2util` 工具庫中的一個子包，提供了一組用於加密和隨機數據生成的工具函數。它包含兩大功能模塊：
1. **RSA 密鑰管理**：支持生成 RSA 密鑰對、從 PEM 格式字符串解析公鑰和私鑰，以及將公鑰和私鑰導出為 PEM 格式字符串，適用於數據加密、數字簽名或身份驗證等場景。
2. **隨機數據生成**：支持生成隨機字符串、字節、數字、浮點數以及從切片中隨機選擇元素，適用於令牌生成、隨機抽樣或加密密鑰生成等場景。
此包基於 Go 的 `crypto/rand`、`crypto/rsa` 和 `crypto/x509` 包，確保安全性和可靠性。

`e2crypto` is a sub-package of the `e2util` library, providing a set of utility functions for cryptography and random data generation. It includes two main functional modules:
1. **RSA Key Management**: Supports generating RSA key pairs, parsing public and private keys from PEM format strings, and exporting public and private keys as PEM format strings, suitable for scenarios like data encryption, digital signatures, or authentication.
2. **Random Data Generation**: Supports generating random strings, bytes, numbers, floats, and selecting random elements from slices, suitable for token creation, random sampling, or cryptographic key generation.
This package is built on Go's `crypto/rand`, `crypto/rsa`, and `crypto/x509` packages, ensuring security and reliability.

---

## 使用方法 / Usage

### 1. 生成 RSA 密鑰對 / Generating an RSA Key Pair

使用 `GenerateRsaKeyPair` 生成一對 RSA 密鑰（私鑰和公鑰）。

```go
package main

import (
"fmt"
"github.com/e2u/e2util/e2crypto"
)

func main() {
// 生成 RSA 密鑰對（bits 傳 0 使用預設 3072 位，低於 2048 位會報錯）
privateKey, publicKey, err := e2crypto.GenerateRsaKeyPair(0)
if err != nil {
fmt.Println("生成密鑰失敗:", err)
return
}
fmt.Println("私鑰:", privateKey)
fmt.Println("公鑰:", publicKey)
}
```

Use `GenerateRsaKeyPair` to generate a pair of RSA keys (private and public).

```go
package main

import (
"fmt"
"github.com/e2u/e2util/e2crypto"
)

func main() {
// Generate an RSA key pair (bits=0 uses the default 3072; below 2048 errors)
privateKey, publicKey, err := e2crypto.GenerateRsaKeyPair(0)
if err != nil {
fmt.Println("Failed to generate keys:", err)
return
}
fmt.Println("Private Key:", privateKey)
fmt.Println("Public Key:", publicKey)
}
```

### 2. 導出 RSA 私鑰為 PEM 格式 / Exporting RSA Private Key as PEM String

使用 `ExportRsaPrivateKeyAsPemStr` 將 RSA 私鑰導出為 PEM 格式字符串。

```go
package main

import (
"fmt"
"github.com/e2u/e2util/e2crypto"
)

func main() {
privateKey, _, _ := e2crypto.GenerateRsaKeyPair(0)
// 導出私鑰為 PEM 格式
pemStr := e2crypto.ExportRsaPrivateKeyAsPemStr(privateKey)
fmt.Println("私鑰 PEM:", pemStr)
}
```

Use `ExportRsaPrivateKeyAsPemStr` to export an RSA private key as a PEM format string.

```go
package main

import (
"fmt"
"github.com/e2u/e2util/e2crypto"
)

func main() {
privateKey, _, _ := e2crypto.GenerateRsaKeyPair(0)
// Export the private key as PEM format
pemStr := e2crypto.ExportRsaPrivateKeyAsPemStr(privateKey)
fmt.Println("Private Key PEM:", pemStr)
}
```

### 3. 導出 RSA 公鑰為 PEM 格式 / Exporting RSA Public Key as PEM String

使用 `ExportRsaPublicKeyAsPemStr` 將 RSA 公鑰導出為 PEM 格式字符串。

```go
package main

import (
"fmt"
"github.com/e2u/e2util/e2crypto"
)

func main() {
_, publicKey, _ := e2crypto.GenerateRsaKeyPair(0)
// 導出公鑰為 PEM 格式
pemStr, err := e2crypto.ExportRsaPublicKeyAsPemStr(publicKey)
if err != nil {
fmt.Println("導出公鑰失敗:", err)
return
}
fmt.Println("公鑰 PEM:", pemStr)
}
```

Use `ExportRsaPublicKeyAsPemStr` to export an RSA public key as a PEM format string.

```go
package main

import (
"fmt"
"github.com/e2u/e2util/e2crypto"
)

func main() {
_, publicKey, _ := e2crypto.GenerateRsaKeyPair(0)
// Export the public key as PEM format
pemStr, err := e2crypto.ExportRsaPublicKeyAsPemStr(publicKey)
if err != nil {
fmt.Println("Failed to export public key:", err)
return
}
fmt.Println("Public Key PEM:", pemStr)
}
```

### 4. 從 PEM 字符串解析 RSA 私鑰 / Parsing RSA Private Key from PEM String

使用 `ParseRsaPrivateKeyFromPemString` 從 PEM 格式字符串解析 RSA 私鑰。

```go
package main

import (
"fmt"
"github.com/e2u/e2util/e2crypto"
)

func main() {
privateKey, _, _ := e2crypto.GenerateRsaKeyPair(0)
pemStr := e2crypto.ExportRsaPrivateKeyAsPemStr(privateKey)
// 從 PEM 字符串解析私鑰
parsedKey, err := e2crypto.ParseRsaPrivateKeyFromPemString(pemStr)
if err != nil {
fmt.Println("解析私鑰失敗:", err)
return
}
fmt.Println("解析出的私鑰:", parsedKey)
}
```

Use `ParseRsaPrivateKeyFromPemString` to parse an RSA private key from a PEM format string.

```go
package main

import (
"fmt"
"github.com/e2u/e2util/e2crypto"
)

func main() {
privateKey, _, _ := e2crypto.GenerateRsaKeyPair(0)
pemStr := e2crypto.ExportRsaPrivateKeyAsPemStr(privateKey)
// Parse the private key from PEM string
parsedKey, err := e2crypto.ParseRsaPrivateKeyFromPemString(pemStr)
if err != nil {
fmt.Println("Failed to parse private key:", err)
return
}
fmt.Println("Parsed Private Key:", parsedKey)
}
```

### 5. 從 PEM 字符串解析 RSA 公鑰 / Parsing RSA Public Key from PEM String

使用 `ParseRsaPublicKeyFromPemStr` 從 PEM 格式字符串解析 RSA 公鑰。

```go
package main

import (
"fmt"
"github.com/e2u/e2util/e2crypto"
)

func main() {
_, publicKey, _ := e2crypto.GenerateRsaKeyPair(0)
pemStr, _ := e2crypto.ExportRsaPublicKeyAsPemStr(publicKey)
// 從 PEM 字符串解析公鑰
parsedKey, err := e2crypto.ParseRsaPublicKeyFromPemStr(pemStr)
if err != nil {
fmt.Println("解析公鑰失敗:", err)
return
}
fmt.Println("解析出的公鑰:", parsedKey)
}
```

Use `ParseRsaPublicKeyFromPemStr` to parse an RSA public key from a PEM format string.

```go
package main

import (
"fmt"
"github.com/e2u/e2util/e2crypto"
)

func main() {
_, publicKey, _ := e2crypto.GenerateRsaKeyPair(0)
pemStr, _ := e2crypto.ExportRsaPublicKeyAsPemStr(publicKey)
// Parse the public key from PEM string
parsedKey, err := e2crypto.ParseRsaPublicKeyFromPemStr(pemStr)
if err != nil {
fmt.Println("Failed to parse public key:", err)
return
}
fmt.Println("Parsed Public Key:", parsedKey)
}
```

### 6. 生成隨機字符串 / Generating a Random String

使用 `RandomString` 生成指定長度的隨機字符串，採用預定義的字符集。

```go
package main

import (
"fmt"
"github.com/e2u/e2util/e2crypto"
)

func main() {
// 生成長度為 10 的隨機字符串
str, err := e2crypto.RandomString(10)
if err != nil {
fmt.Println("生成字符串失敗:", err)
return
}
fmt.Println("隨機字符串:", str) // 例如 "Kb9pL2mX7q"
}
```

Use `RandomString` to generate a random string of specified length using a predefined character set.

```go
package main

import (
"fmt"
"github.com/e2u/e2util/e2crypto"
)

func main() {
// Generate a random string of length 10
str, err := e2crypto.RandomString(10)
if err != nil {
fmt.Println("Failed to generate string:", err)
return
}
fmt.Println("Random string:", str) // e.g., "Kb9pL2mX7q"
}
```

### 7. 生成隨機字節 / Generating Random Bytes

使用 `RandomBytes` 生成指定長度的隨機字節切片。

```go
package main

import (
"fmt"
"github.com/e2u/e2util/e2crypto"
)

func main() {
// 生成 16 個隨機字節
bytes, err := e2crypto.RandomBytes(16)
if err != nil {
fmt.Println("生成字節失敗:", err)
return
}
fmt.Printf("隨機字節: %x\n", bytes) // 例如 "1a2b3c4d5e6f7g8h9i0j"
}
```

Use `RandomBytes` to generate a slice of random bytes of specified length.

```go
package main

import (
"fmt"
"github.com/e2u/e2util/e2crypto"
)

func main() {
// Generate 16 random bytes
bytes, err := e2crypto.RandomBytes(16)
if err != nil {
fmt.Println("Failed to generate bytes:", err)
return
}
fmt.Printf("Random bytes: %x\n", bytes) // e.g., "1a2b3c4d5e6f7g8h9i0j"
}
```

### 8. 生成隨機數字 / Generating a Random Number

使用 `RandomNumber` 生成指定範圍內的隨機整數。

```go
package main

import (
"fmt"
"github.com/e2u/e2util/e2crypto"
)

func main() {
// 生成 1 到 100 之間的隨機整數
num, err := e2crypto.RandomNumber(1, 100)
if err != nil {
fmt.Println("生成數字失敗:", err)
return
}
fmt.Println("隨機數字:", num) // 例如 42
}
```

Use `RandomNumber` to generate a random integer within a specified range.

```go
package main

import (
"fmt"
"github.com/e2u/e2util/e2crypto"
)

func main() {
// Generate a random integer between 1 and 100
num, err := e2crypto.RandomNumber(1, 100)
if err != nil {
fmt.Println("Failed to generate number:", err)
return
}
fmt.Println("Random number:", num) // e.g., 42
}
```

### 9. 生成隨機浮點數 / Generating a Random Float

使用 `RandomFloat` 生成指定範圍內的隨機浮點數。

```go
package main

import (
"fmt"
"github.com/e2u/e2util/e2crypto"
)

func main() {
// 生成 0.0 到 1.0 之間的隨機浮點數
f, err := e2crypto.RandomFloat(0.0, 1.0)
if err != nil {
fmt.Println("生成浮點數失敗:", err)
return
}
fmt.Printf("隨機浮點數: %.6f\n", f) // 例如 0.732145
}
```

Use `RandomFloat` to generate a random floating-point number within a specified range.

```go
package main

import (
"fmt"
"github.com/e2u/e2util/e2crypto"
)

func main() {
// Generate a random float between 0.0 and 1.0
f, err := e2crypto.RandomFloat(0.0, 1.0)
if err != nil {
fmt.Println("Failed to generate float:", err)
return
}
fmt.Printf("Random float: %.6f\n", f) // e.g., 0.732145
}
```

### 10. 隨機選擇元素 / Selecting a Random Element

使用 `RandomElement` 從切片中隨機選擇一個元素。

```go
package main

import (
"fmt"
"github.com/e2u/e2util/e2crypto"
)

func main() {
// 從切片中隨機選擇一個元素
items := []string{"蘋果", "香蕉", "橙子"}
item, err := e2crypto.RandomElement(items)
if err != nil {
fmt.Println("選擇元素失敗:", err)
return
}
fmt.Println("隨機元素:", item) // 例如 "香蕉"
}
```

Use `RandomElement` to pick a random element from a slice.

```go
package main

import (
"fmt"
"github.com/e2u/e2util/e2crypto"
)

func main() {
// Select a random element from a slice
items := []string{"apple", "banana", "orange"}
item, err := e2crypto.RandomElement(items)
if err != nil {
fmt.Println("Failed to select element:", err)
return
}
fmt.Println("Random element:", item) // e.g., "banana"
}
```

### 11. 密碼雜湊與驗證 / Password Hashing and Verification

使用 bcrypt 雜湊密碼（最短 `MinPasswordLength`=8 字元），並以 `VerifyPassword` 驗證。

```go
package main

import (
    "fmt"
    "github.com/e2u/e2util/e2crypto"
)

func main() {
    // 預設 cost=10；密碼過短會返回錯誤
    hash, err := e2crypto.HashPassword("my-secret-password")
    if err != nil {
        fmt.Println(err)
        return
    }
    fmt.Println(e2crypto.VerifyPassword("my-secret-password", hash)) // true

    // 自訂 cost（4-31，越高越安全但越慢）
    hash2, err := e2crypto.HashPasswordWithCost("my-secret-password", 12)
    _ = hash2
}
```

### 12. AES-GCM 加解密與密鑰派生 / AES-GCM Encryption and Key Derivation

`GCMEncryptData` 輸出 base64 字符串（內含隨機 nonce），`GCMDecryptData` 還原明文；密鑰長度須為 16/24/32 位元組。`DeriveKey` 以 HKDF-SHA256 派生 32 位元組密鑰。

```go
package main

import (
    "fmt"
    "github.com/e2u/e2util/e2crypto"
)

func main() {
    key, err := e2crypto.RandomBytes(32) // AES-256
    if err != nil {
        return
    }
    enc, err := e2crypto.GCMEncryptData([]byte("hello"), key)
    if err != nil {
        return
    }
    plain, err := e2crypto.GCMDecryptData(enc, key)
    if err != nil {
        return
    }
    fmt.Println(string(plain)) // hello

    // 從任意輸入派生密鑰（HKDF-SHA256，輸出 32 位元組）
    dk, err := e2crypto.DeriveKey([]byte("master-secret"), "my-usage-context")
    _ = dk
}
```

### 13. HMAC 計算與驗證 / HMAC Computation and Verification

```go
package main

import (
    "fmt"
    "github.com/e2u/e2util/e2crypto"
)

func main() {
    key := []byte("shared-secret")
    data := []byte("payload")

    mac := e2crypto.HMACSHA256(key, data) // hex 字符串
    fmt.Println(e2crypto.VerifyHMAC(key, data, mac)) // true

    mac512 := e2crypto.HMACSHA512(key, data)
    _ = mac512
}
```

### 14. RSA 簽名與驗簽 / RSA Signing and Verification

支援 SHA256/SHA384/SHA512（PKCS1v15），簽名為 base64 字符串。

```go
package main

import (
    "fmt"
    "github.com/e2u/e2util/e2crypto"
)

func main() {
    priv, pub, err := e2crypto.GenerateRsaKeyPair(0)
    if err != nil {
        return
    }
    opts := e2crypto.DefaultSignOptions() // SHA256
    data := []byte("message to sign")

    sig, err := e2crypto.Sign(priv, data, opts)
    if err != nil {
        return
    }
    fmt.Println(e2crypto.Verify(pub, data, sig, opts)) // nil 表示驗簽通過

    // 其他算法：e2crypto.SignOptions{Algorithm: e2crypto.SignatureAlgorithmSHA512}
    // PEM 便捷函數：SignWithPem / VerifyWithPem
}
```

### 15. TOTP 動態密碼 / TOTP One-Time Codes

```go
package main

import (
    "fmt"
    "time"
    "github.com/e2u/e2util/e2crypto"
)

func main() {
    secret, err := e2crypto.GenerateTOTPSecret() // base32 密鑰
    if err != nil {
        return
    }
    cfg := e2crypto.DefaultTOTPConfig(secret) // 6 位、SHA1、週期 30 秒
    if err := cfg.Validate(); err != nil {
        return
    }
    code, err := e2crypto.GenerateTOTP(secret, time.Now(), cfg.Period)
    if err != nil {
        return
    }
    fmt.Println(code)
    // skew=1 允許前後各一個週期的時鐘偏移
    fmt.Println(e2crypto.VerifyTOTPWithConfig(cfg, code, time.Now(), 1)) // true
}
```

### 16. Must 系列便捷函數 / Must Helpers

出錯時返回零值並忽略錯誤，僅適用於可容忍失敗的場景。

```go
package main

import (
    "fmt"
    "github.com/e2u/e2util/e2crypto"
)

func main() {
    fmt.Println(e2crypto.MustRandomString(16))
    fmt.Printf("%x\n", e2crypto.MustRandomBytes(16))
    fmt.Println(e2crypto.MustRandomNumber(1, 100))
    fmt.Println(e2crypto.MustRandomFloat(0.0, 1.0))
    fmt.Println(e2crypto.MustRandomElement([]string{"a", "b", "c"}))
}
```

---

## 安裝步驟 / Installation Steps

1. **確保 Go 環境 / Ensure Go Environment**：確認已安裝 Go（建議 1.16 或以上版本）。Confirm Go (1.16 or higher recommended) is installed.
2. **下載項目 / Download the Package**：在終端運行以下命令 / run in your terminal:

   ```bash
   go get -u github.com/e2u/e2util/e2crypto
   ```

3. **驗證安裝 / Verify Installation**：導入 `github.com/e2u/e2util/e2crypto` 後運行 `go build` 或 `go run`，無錯誤即安裝成功。Import the package and run `go build` or `go run`; success means it is installed.

---

## 功能描述 / Features

- **RSA 密鑰對生成**：`GenerateRsaKeyPair(bits)` 生成指定位數的 RSA 密鑰對；`bits` 為 0 時使用預設 `DefaultRSAKeyBits`（3072 位），低於 `MinRSAKeyBits`（2048 位）會返回錯誤。
- **RSA 密鑰導出**：`ExportRsaPrivateKeyAsPemStr` 和 `ExportRsaPublicKeyAsPemStr` 將私鑰和公鑰導出為 PEM 格式字符串。
- **RSA 密鑰解析**：`ParseRsaPrivateKeyFromPemString` 和 `ParseRsaPublicKeyFromPemStr` 從 PEM 格式字符串解析私鑰和公鑰。
- **隨機字符串生成**：`RandomString` 使用 62 個字符的字母表（A-Z, a-z, 0-9）生成安全的隨機字符串。
- **隨機字節**：`RandomBytes` 提供安全的隨機字節切片，適用於加密或其他用途。
- **隨機數字**：`RandomNumber` 在指定範圍內生成整數，支持泛型整數類型。
- **隨機浮點數**：`RandomFloat` 在指定範圍內生成浮點數，具有精細精度。
- **隨機元素選擇**：`RandomElement` 從任意切片中隨機挑選元素，支持泛型類型。
- **錯誤處理**：所有函數均針對無效輸入（例如負長度、空切片、無效範圍或無效密鑰格式）返回錯誤。
- **密碼雜湊**：`HashPassword`/`HashPasswordWithCost` 使用 bcrypt（預設 cost `DefaultPasswordHashCost`=10），`VerifyPassword` 驗證；最短長度 `MinPasswordLength`（8）。
- **AES-GCM 對稱加密**：`GCMEncryptData`/`GCMDecryptData` 提供帶隨機 nonce 的 AES-GCM 加解密（base64 輸出）；`DeriveKey` 用 HKDF-SHA256 從任意輸入派生 32 位元組密鑰。
- **HMAC**：`HMACSHA256`/`HMACSHA512` 計算訊息認證碼（hex 字符串），`VerifyHMAC` 以恆定時間比較驗證（HMAC-SHA256）。
- **RSA 簽名**：`Sign`/`Verify` 支援 SHA256/SHA384/SHA512（PKCS1v15，base64 簽名），`SignWithPem`/`VerifyWithPem` 直接接受 PEM 字符串；預設選項 `DefaultSignOptions()`。
- **TOTP**：`GenerateTOTPSecret` 生成 base32 密鑰；`TOTPConfig`/`DefaultTOTPConfig` 配置（位數、算法 SHA1/SHA256/SHA512、週期）；`GenerateTOTP`/`VerifyTOTPWithConfig` 生成與驗證（支援時鐘偏移 skew）。
- **Must 系列**：`MustRandomString`、`MustRandomBytes`、`MustRandomNumber`、`MustRandomFloat`、`MustRandomElement` 為忽略錯誤的便捷版本。
- **常量**：`DefaultRSAKeyBits`（3072）、`MinRSAKeyBits`（2048）、`MinPasswordLength`（8）、`DefaultPasswordHashCost`（10）。

- **RSA Key Pair Generation**: `GenerateRsaKeyPair(bits)` generates an RSA key pair; `bits` of 0 falls back to `DefaultRSAKeyBits` (3072), and anything below `MinRSAKeyBits` (2048) returns an error.
- **RSA Key Export**: `ExportRsaPrivateKeyAsPemStr` and `ExportRsaPublicKeyAsPemStr` export private and public keys as PEM format strings.
- **RSA Key Parsing**: `ParseRsaPrivateKeyFromPemString` and `ParseRsaPublicKeyFromPemStr` parse private and public keys from PEM format strings.
- **Random String Generation**: `RandomString` generates secure random strings using a 62-character alphabet (A-Z, a-z, 0-9).
- **Random Bytes**: `RandomBytes` provides a secure random byte slice for cryptographic or general use.
- **Random Numbers**: `RandomNumber` generates integers within a specified range, supporting generic integer types.
- **Random Floats**: `RandomFloat` produces floating-point numbers within a range, with fine-grained precision.
- **Random Element Selection**: `RandomElement` picks a random item from any slice, supporting generic types.
- **Error Handling**: All functions return errors for invalid inputs (e.g., negative length, empty slice, invalid range, or invalid key format).
- **Password Hashing**: `HashPassword`/`HashPasswordWithCost` use bcrypt (default cost 10); `VerifyPassword` checks a password against the hash; minimum length `MinPasswordLength` (8).
- **AES-GCM**: `GCMEncryptData`/`GCMDecryptData` provide AES-GCM encryption with a random nonce (base64 output); `DeriveKey` derives a 32-byte key from any input via HKDF-SHA256.
- **HMAC**: `HMACSHA256`/`HMACSHA512` compute hex-encoded MACs; `VerifyHMAC` verifies in constant time (HMAC-SHA256).
- **RSA Signing**: `Sign`/`Verify` support SHA256/SHA384/SHA512 (PKCS1v15, base64 signatures); `SignWithPem`/`VerifyWithPem` take PEM strings directly; defaults via `DefaultSignOptions()`.
- **TOTP**: `GenerateTOTPSecret` creates a base32 secret; `TOTPConfig`/`DefaultTOTPConfig` configure digits, algorithm (SHA1/SHA256/SHA512) and period; `GenerateTOTP`/`VerifyTOTPWithConfig` generate and verify with clock skew tolerance.
- **Must Helpers**: `MustRandomString`, `MustRandomBytes`, `MustRandomNumber`, `MustRandomFloat`, `MustRandomElement` ignore errors.
- **Constants**: `DefaultRSAKeyBits` (3072), `MinRSAKeyBits` (2048), `MinPasswordLength` (8), `DefaultPasswordHashCost` (10).

---

## 注意事項 / Security Notes

- **金鑰管理**：私鑰、TOTP secret、AES key 請妥善保管（KMS / Secret Manager / 環境變量），切勿提交到版本庫或寫死在源碼中。Keep private keys, TOTP secrets and AES keys out of the repo; use a KMS or secret manager.
- **簽名算法**：`Sign`/`Verify` 使用 RSA PKCS1v15（非 PSS）；如需更強保證請評估 PSS 方案。`VerifyHMAC` 使用恆定時間比較，防時序攻擊。Signing uses PKCS1v15 (not PSS); HMAC verification is constant-time.
- **AES-GCM 密鑰長度**：必須為 16/24/32 位元組（AES-128/192/256），否則 `aes.NewCipher` 報錯；密鑰洩漏會導致機密性完全失效。The GCM key must be 16/24/32 bytes; a leaked key breaks confidentiality entirely.
- **bcrypt cost**：cost 越高越安全但越慢，範圍 4-31；生產環境建議 ≥ 10（`DefaultPasswordHashCost`）。Higher bcrypt cost is safer but slower; keep it >= 10 in production.
- **TOTP 算法**：預設 `TOTPAlgorithmSHA1` 為 RFC 6238 標準、相容性最好；SHA256/SHA512 可選。SHA1 is the RFC 6238 default chosen for compatibility.
- **Must 系列會吞錯誤**：出錯時返回零值（空字符串、0、nil 元素等），僅用於可容忍失敗的場景。The Must* helpers swallow errors and return zero values.
- **`RandomString` 字符集**：使用 62 字符字母表（A-Z a-z 0-9）；如需更高熵請直接用 `RandomBytes`。`RandomString` uses a 62-char alphabet; prefer `RandomBytes` for higher entropy.

---

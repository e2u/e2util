# e2jwt

用 HMAC（HS256）簽發／驗證 JWT；可選擇把 subject JSON 用 AES-GCM 加密後放進 `sub`。

HMAC (HS256) JWT issue/verify, with optional AES-GCM encryption of the JSON subject in `sub`.

## 安裝 / Installation

```bash
go get github.com/e2u/e2util/e2jwt
```

## 功能 / Features

- **明文 subject / Plain subject**（subject 先 JSON 序列化，原樣放進 `sub`）：
  - `GenerateWithSubject(subject any, claims *jwt.RegisteredClaims, secretKey []byte) (string, error)`
  - `VerifyWithSubject[T any](tokenString string, secretKey []byte) (T, error)`
- **加密 subject / Encrypted subject**（subject JSON 先用從 secretKey 派生的 AES key 做 GCM 加密，密文放進 `sub`）：
  - `GenerateWithEncryptSubject(subject any, claims *jwt.RegisteredClaims, secretKey []byte) (string, error)`
  - `VerifyWithEncryptSubject[T any](tokenString string, secretKey []byte) (T, error)`
  - `VerifyWithEncryptSubjectAndClaims[T any](tokenString string, secretKey []byte) (T, jwt.Claims, error)`（額外回傳 claims）
- 簽發時自動填入 `IssuedAt`、`NotBefore`；驗證時可容忍 `Bearer ` 前綴；只接受 HMAC 簽名演算法。

## 用法 / Usage

明文 subject：

```go
import (
    "time"

    "github.com/e2u/e2util/e2jwt"
    "github.com/golang-jwt/jwt/v5"
)

type Sub struct {
    UserID string `json:"user_id"`
}

secret := []byte("secret-key")
claims := &jwt.RegisteredClaims{
    ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
}

token, err := e2jwt.GenerateWithSubject(Sub{UserID: "u1"}, claims, secret)
if err != nil {
    panic(err)
}

sub, err := e2jwt.VerifyWithSubject[Sub](token, secret)
if err != nil {
    panic(err)
}
println(sub.UserID) // u1
```

加密 subject（`sub` 內容是 AES-GCM 密文，非明文 JSON）：

```go
token, err := e2jwt.GenerateWithEncryptSubject(Sub{UserID: "u1"}, claims, secret)

sub, err := e2jwt.VerifyWithEncryptSubject[Sub](token, secret)
// 或同時取回 claims：
sub, claimsOut, err := e2jwt.VerifyWithEncryptSubjectAndClaims[Sub](token, secret)
```

## 注意事項 / Notes

- 加密模式的 AES key 由 `secretKey` 派生（見 `e2crypto.DeriveKey`），簽發與驗證必須使用同一個 `secretKey`。
- `secretKey` 過短時 HMAC 安全性不足，生產環境請使用足夠長度的隨機密鑰。
- 依賴 `github.com/golang-jwt/jwt/v5` 與本 repo 的 `e2crypto`、`e2json`。

# e2awsv2

遺留 stub 套件：本包已不含任何 export；AWS SDK Go v2 的輔助全數搬到 [`e2aws`](../e2aws)。

Leftover stub package with no exports; all AWS SDK for Go v2 helpers moved to [`e2aws`](../e2aws).

> 版本說明：本 repo 沒有 AWS SDK v1（`github.com/aws/aws-sdk-go`）的封裝；[`e2aws`](../e2aws) 與 [`e2awsv2`](.) 都基於 **AWS SDK Go v2**，差別只在 `e2aws` 是正式入口、`e2awsv2` 僅供舊代碼相容。
>
> Version note: there is no AWS SDK v1 wrapper in this repo; both [`e2aws`](../e2aws) and [`e2awsv2`](.) use **AWS SDK for Go v2** — `e2aws` is the canonical entry, `e2awsv2` exists only for backward compatibility.

## 現況 / Status

- `package e2awsv2`：僅有 package 註解，無任何導出符號。
- [`e2awsv2/e2s3v2`](e2s3v2)：仍提供 `New` 與 `ParseS3Path` 以相容舊代碼。

## 請改用 / Prefer

```go
import (
    "github.com/e2u/e2util/e2aws"        // NewSession 等共用設定
    "github.com/e2u/e2util/e2aws/e2s3"   // S3 封裝
)
```

```go
cfg := e2aws.NewSession("us-east-1")
s := e2s3.New(cfg)
_ = s.PutContentObject("my-bucket", "hello.txt", []byte("hi"))
```

## 注意事項 / Notes

- 新代碼請勿 import 本套件；舊代碼遷移時把 `e2awsv2/...` 換成 `e2aws/...` 即可，函式簽名相同（皆為 SDK v2 型別）。
- AWS 操作需要有效憑證與 region（見 [`e2aws.NewSession`](../e2aws/README.md)）。

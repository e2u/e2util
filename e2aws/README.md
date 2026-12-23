# e2aws

AWS SDK Go v2 共用入口：`NewSession` 建立 `aws.Config`，另提供本機主機名／外部 IPv4 與舊版 `UploadToS3`。S3、SQS、DynamoDB 的封裝在子套件。

Shared entry point for AWS SDK for Go v2: `NewSession` builds an `aws.Config`, plus local hostname / external IPv4 helpers and a legacy `UploadToS3`. S3, SQS and DynamoDB wrappers live in subpackages.

> 版本說明：本 repo 的 AWS 套件全部基於 **AWS SDK Go v2**（`github.com/aws/aws-sdk-go-v2`）。[`e2aws`](.) 為正式入口；[`e2awsv2`](../e2awsv2) 只是遺留 stub，新代碼請勿使用。
>
> Version note: all AWS packages in this repo use **AWS SDK for Go v2**. [`e2aws`](.) is the canonical entry; [`e2awsv2`](../e2awsv2) is only a leftover stub — do not use it for new code.

## 安裝 / Installation

```bash
go get github.com/e2u/e2util/e2aws
```

## 功能 / Features

- **連線 / Session**
  - `NewSession(region string, optFns ...func(*config.LoadOptions) error) aws.Config`
  - 自動帶入 region；載入失敗時只記 logrus 錯誤並回傳空的 `aws.Config`（不 panic、不回 error）
- **主機 / Host**
  - `GetHostName() (string, error)`、`MustGetHostName() string`（結果有快取）
  - `GetIP() (string, error)`、`MustGetIP() string` — 目前實例的外部 IPv4，實作為 `e2os.ExternalIP`
- **舊版上傳 / Legacy**
  - `UploadToS3(cfg aws.Config, localfile, bucket, s3path string) error` — 不推薦，請改用 [`e2s3`](e2s3)
- **子套件 / Subpackages**
  - [`e2s3`](e2s3)：上傳、下載、預簽名、列出、複製、刪除
  - [`e2sqs`](e2sqs)：Sending/receiving/deleting、列隊、佇列屬性
  - [`e2dynamodb`](e2dynamodb)：Put/Get/Delete、Scan/Query 分頁

## 用法 / Usage

```go
package main

import (
    "fmt"

    "github.com/aws/aws-sdk-go-v2/aws"
    "github.com/aws/aws-sdk-go-v2/config"
    "github.com/e2u/e2util/e2aws"
    "github.com/e2u/e2util/e2aws/e2s3"
)

func main() {
    // 預設走 SDK v2 的憑證鏈：環境變數、~/.aws/credentials、EC2/ECS IAM Role 等
    cfg := e2aws.NewSession("us-east-1")

    // 需要除錯日誌時，於 optFns 傳入
    cfg = e2aws.NewSession("us-east-1",
        config.WithClientLogMode(aws.LogRequestWithBody|aws.LogResponseWithBody),
    )

    s := e2s3.New(cfg)
    if err := s.PutContentObject("my-bucket", "hello.txt", []byte("hi")); err != nil {
        panic(err)
    }

    fmt.Println(e2aws.MustGetHostName(), e2aws.MustGetIP())
}
```

## 注意事項 / Notes

- 所有函式皆使用 `context.Background()`，無法由外面傳入 ctx／取消。
- `NewSession` 不回傳 error；載入失敗時請留意 logrus 的 `aws new session error` 日誌，後續呼叫會因空 `aws.Config` 而失敗。
- `GetIP` 仰賴對外查詢（`e2os.ExternalIP`），本機開發環境可能失敗並回空字串（`MustGetIP`）。
- AWS 操作需要有效憑證與 region；請先設定 `AWS_ACCESS_KEY_ID`／`AWS_SECRET_ACCESS_KEY`（或 IAM Role），Region 以 `NewSession` 參數為準。

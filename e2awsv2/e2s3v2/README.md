# e2s3v2

遺留相容包：只保留 `New` 與 `ParseS3Path`（AWS SDK Go v2）。新代碼請用 [`e2aws/e2s3`](../../e2aws/e2s3)，功能完整且 API 相容。

Leftover compatibility package: only `New` and `ParseS3Path` (AWS SDK for Go v2). New code should use [`e2aws/e2s3`](../../e2aws/e2s3), which is a superset with compatible signatures.

## 安裝 / Installation

```bash
go get github.com/e2u/e2util/e2awsv2/e2s3v2
```

## 功能 / Features

- **建構 / Constructor**：`New(cfg aws.Config, optFns ...func(*s3.Options)) *S3`
- **路徑 / Path**：`ParseS3Path(s3path string) (bucket, key string, err error)` — 解析 `s3://bucket/key/subkey/file`；缺少 `s3://` 前綴會回錯

## 用法 / Usage

```go
package main

import (
    "fmt"

    "github.com/e2u/e2util/e2aws"
    "github.com/e2u/e2util/e2awsv2/e2s3v2"
)

func main() {
    cfg := e2aws.NewSession("us-east-1")
    s := e2s3v2.New(cfg)

    bucket, key, err := s.ParseS3Path("s3://my-bucket/path/file.txt")
    if err != nil {
        panic(err)
    }
    fmt.Println(bucket, key) // my-bucket path/file.txt
}
```

## 注意事項 / Notes

- 本套件只有路徑解析，沒有上傳／下載／預簽名等功能；那些在 [`e2aws/e2s3`](../../e2aws/e2s3)。
- 需要有效 AWS 憑證與 region（`cfg` 取自 `e2aws.NewSession` 或 SDK v2 的 `config.LoadDefaultConfig`）。

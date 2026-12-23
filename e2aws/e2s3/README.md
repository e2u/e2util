# e2s3

AWS SDK Go v2 的 S3 封裝：上傳、下載、預簽名 URL、分頁列出、複製、刪除，以及 `s3://` 路徑解析。

S3 helpers on AWS SDK for Go v2: upload, download, presigned URLs, paginated listing, copy, delete, and `s3://` path parsing.

## 安裝 / Installation

```bash
go get github.com/e2u/e2util/e2aws/e2s3
```

## 功能 / Features

- **路徑 / Path**
  - `ParseS3Path(s3path string) (bucket, key string, err error)` — 解析 `s3://bucket/key/subkey/file`
- **寫入 / Write**
  - `PutContentObject(bucketName, key string, content []byte, opts ...*s3.PutObjectInput) error` — 直接寫位元組
  - `UploadWithFilePath(localFile, bucket, key string) (location string, err error)` — 上傳本機檔（經 `manager.Uploader`，支援大檔分段）
  - `Upload(bucket, key string, input *s3.PutObjectInput) (location string, err error)` — 可自訂 ContentType、Metadata 等屬性
- **讀取 / Read**
  - `GetObject(bucketName, key string, opts ...*s3.GetObjectInput) ([]byte, error)`
  - `ListBucketFiles(bucketName, prefix string, fn func(objs []types.Object, lastPage bool)) error` — ListObjectsV2 分頁回呼
- **預簽名 / Presign**
  - `PreSignedGetObjectURL(bucketName, key string, expires time.Duration) (string, error)`
  - `PreSignedPutObjectURL(bucketName, key string, expires time.Duration, opts ...*s3.PutObjectInput) (string, error)`
- **管理 / Manage**
  - `DeleteObject(bucket, key string) error`
  - `CopyObject(srcObject, targetObject string) error` — 兩端皆為 `s3://bucket/key` 完整路徑
- **建構 / Constructor**：`New(cfg aws.Config, optFns ...func(*s3.Options)) *S3`

## 用法 / Usage

```go
package main

import (
    "fmt"
    "time"

    "github.com/aws/aws-sdk-go-v2/aws"
    "github.com/aws/aws-sdk-go-v2/service/s3"
    s3types "github.com/aws/aws-sdk-go-v2/service/s3/types"
    "github.com/e2u/e2util/e2aws"
    "github.com/e2u/e2util/e2aws/e2s3"
)

func main() {
    cfg := e2aws.NewSession("us-east-1")
    s := e2s3.New(cfg)

    // s3://bucket/key → bucket, key（開頭斜線會自動去除）
    bucket, key, err := s.ParseS3Path("s3://my-bucket/dir/file.txt")
    if err != nil {
        panic(err)
    }

    // 寫：直接位元組 / 本機檔 / 自訂屬性
    _ = s.PutContentObject(bucket, key, []byte("hello"))
    loc, _ := s.UploadWithFilePath("./local.txt", bucket, "dir/local.txt")
    fmt.Println(loc)
    _, _ = s.Upload(bucket, "dir/custom.txt", &s3.PutObjectInput{
        ContentType: aws.String("text/plain"),
        Body:        nil, // 由 Uploader 填充
    })

    // 讀：整個物件讀成位元組、分頁列出
    data, _ := s.GetObject(bucket, key)
    fmt.Println(len(data))
    _ = s.ListBucketFiles(bucket, "dir/", func(objs []s3types.Object, lastPage bool) {
        for _, o := range objs {
            fmt.Println(*o.Key)
        }
    })

    // 預簽名 URL（PUT/GET，15 分鐘有效）
    getURL, _ := s.PreSignedGetObjectURL(bucket, key, 15*time.Minute)
    putURL, _ := s.PreSignedPutObjectURL(bucket, key, 15*time.Minute, &s3.PutObjectInput{
        ContentType: aws.String("text/plain"),
    })
    fmt.Println(getURL, putURL)

    // 管理：複製、刪除
    _ = s.CopyObject("s3://my-bucket/dir/file.txt", "s3://my-bucket/backup/file.txt")
    _ = s.DeleteObject(bucket, "dir/custom.txt")
}
```

## 注意事項 / Notes

- `ParseS3Path` 要求 `s3://` 前綴，否則回錯。
- `Upload`/`UploadWithFilePath` 走 `feature/s3/manager` 的 Uploader，適合大檔分段上傳；`PutContentObject` 是一次性 PutObject，只適合小物件。
- 所有呼叫都用 `context.Background()`，無法外傳 ctx／逾時。
- 需要有效 AWS 憑證與 region（見 [`e2aws.NewSession`](../README.md)）。

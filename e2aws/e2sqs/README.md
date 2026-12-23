# e2sqs

AWS SDK Go v2 的 SQS 封裝：send/receive/delete（含批次）、列佇列、取佇列屬性與 URL 解析。

SQS helpers on AWS SDK for Go v2: send/receive/delete (incl. batch), queue listing, queue attributes, and URL parsing.

## 安裝 / Installation

```bash
go get github.com/e2u/e2util/e2aws/e2sqs
```

## 功能 / Features

- **建構 / Constructor**：`New(cfg aws.Config, optFns ...func(*sqs.Options)) *SQS`
- **URL / 路徑**
  - `GetURL(queueName string) (*string, error)` — queue name → queue URL（有 `sync.Map` 快取）
  - `MustGetURL(queueName string) *string` — 忽略錯誤版
  - `ParseSQSPath(sqsPath string) (string, error)` — 解析自訂路徑如 `sqs://my-queue`，回傳 queue name
- **訊息 / Messages**
  - `SendMessage(queueName, message string) error` — 單則
  - `BatchSendMessages(queueName string, messages []string) (int, error)` — 批次，回傳成功筆數
  - `ReceiveMessage(queueName string, maxNumber int64) ([]types.Message, error)`
- **刪除 / Delete**
  - `DeleteMessage(queueName string, message types.Message) error`
  - `BatchDeleteMessages(queueName string, messages []types.Message) (int, error)` — 回傳成功筆數
- **佇列 / Queues**
  - `ListQueues() ([]string, error)` — 所有 queue URL
  - `ListQueueNames() ([]string, error)` — 所有 queue 名稱
  - `GetQueueAttributes(queueName string) (map[string]string, error)`
  - `GetQueueAttributesWithURL(queueURL string) (map[string]string, error)`

## 用法 / Usage

```go
package main

import (
    "fmt"

    "github.com/e2u/e2util/e2aws"
    "github.com/e2u/e2util/e2aws/e2sqs"
)

func main() {
    cfg := e2aws.NewSession("us-east-1")
    q := e2sqs.New(cfg)

    // sqs://my-queue → my-queue
    name, _ := q.ParseSQSPath("sqs://my-queue")
    fmt.Println(name, *q.MustGetURL("my-queue"))

    // 單則與批次發送（批次回傳成功筆數）
    if err := q.SendMessage("my-queue", "hello"); err != nil {
        panic(err)
    }
    ok, _ := q.BatchSendMessages("my-queue", []string{"a", "b", "c"})
    fmt.Println("sent:", ok)

    // 收訊並刪除
    msgs, err := q.ReceiveMessage("my-queue", 10) // maxNumber int64
    if err != nil {
        panic(err)
    }
    for _, m := range msgs {
        if err := q.DeleteMessage("my-queue", m); err != nil {
            panic(err)
        }
    }
}
```

## 注意事項 / Notes

- 所有 API 都以 **queue name** 為參數，內部經 `GetURL` 換成 queue URL 並快取；若 queue 不存在，`MustGetURL` 回 nil，底層呼叫會失敗。
- 批次 API 未在本套件內自動分段，單次超過 10 則請自行分批（SQS batch API 上限）。
- 所有呼叫都用 `context.Background()`；`ReceiveMessage` 未設定 WaitTimeSeconds，屬短輪詢。
- 需要有效 AWS 憑證與 region（見 [`e2aws.NewSession`](../README.md)）。

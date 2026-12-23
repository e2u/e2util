# e2dynamodb

AWS SDK Go v2 的 DynamoDB 封裝：Put、依 PK/SK 的 Get 與 Delete、Scan/Query 分頁回呼。

DynamoDB helpers on AWS SDK for Go v2: put, get/delete by partition/sort key, and paginated scan/query callbacks.

## 安裝 / Installation

```bash
go get github.com/e2u/e2util/e2aws/e2dynamodb
```

## 功能 / Features

- **建構 / Constructor**：`New(tableName string, cfg aws.Config, optFns ...func(*dynamodb.Options)) *DynamoDB`
- **鍵 / Keys**
  - `Key{Type, Name string; Value any}` — 描述一個屬性及型別
  - `BuildKeyValue(k *Key) types.AttributeValue` — 依 `Type` 轉成 DynamoDB AttributeValue
  - 型別常數：`KeyTypeString`(`S`)、`KeyTypeNumber`(`N`)、`KeyTypeBool`、`KeyTypeBinary`(`B`)、`KeyTypeStringArray`(`SS`)、`KeyTypeNumberArray`(`NS`)、`KeyTypeBinaryArray`(`BS`)、`KeyTypeList`(`L`)、`KeyTypeMap`(`M`)、`KeyTypeNull`
- **單筆 / Item**
  - `Put(ar any, opts ...*dynamodb.PutItemInput) error` — 經 `attributevalue.MarshalMap` 序列化（struct 用 `dynamodbav` tag，map 亦可）
  - `GetByPK(partitionKey *Key, outputItem any, opts ...*dynamodb.GetItemInput) error`
  - `GetByPKAndSK(partitionKey, sortKey *Key, outputItem any, opts ...*dynamodb.GetItemInput) error`
  - `DeleteByPK(partitionKey *Key, opts ...*dynamodb.DeleteItemInput) error`
  - `DeleteByPKAndSK(partitionKey, sortKey *Key, opts ...*dynamodb.DeleteItemInput) error`
- **分頁 / Pages**
  - `ScanPages(fn func(page *dynamodb.ScanOutput, lastPage bool) bool, opts ...*dynamodb.ScanInput) error`
  - `QueryPages(fn func(page *dynamodb.QueryOutput, lastPage bool) bool, opts ...*dynamodb.QueryInput) error`
  - 回呼回傳 `false` 可提前中止分頁

## 用法 / Usage

```go
package main

import (
    "fmt"

    "github.com/aws/aws-sdk-go-v2/aws"
    "github.com/aws/aws-sdk-go-v2/service/dynamodb"
    dbtypes "github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
    "github.com/e2u/e2util/e2aws"
    "github.com/e2u/e2util/e2aws/e2dynamodb"
)

type User struct {
    PK   string `dynamodbav:"pk"`
    Name string `dynamodbav:"name"`
}

func main() {
    cfg := e2aws.NewSession("us-east-1")
    db := e2dynamodb.New("users", cfg)

    // 寫入：struct（dynamodbav tag）或 map 皆可
    if err := db.Put(User{PK: "u1", Name: "ada"}); err != nil {
        panic(err)
    }

    // 讀取：Key 的名稱與型別須與表的主鍵定義一致
    pk := &e2dynamodb.Key{Type: e2dynamodb.KeyTypeString, Name: "pk", Value: "u1"}
    var u User
    if err := db.GetByPK(pk, &u); err != nil {
        panic(err)
    }
    fmt.Println(u.Name)

    // Query 分頁（回呼回傳 true 繼續，false 提前中止）
    total := 0
    err := db.QueryPages(
        func(page *dynamodb.QueryOutput, lastPage bool) bool {
            total += len(page.Items)
            return true
        },
        &dynamodb.QueryInput{
            KeyConditionExpression: aws.String("pk = :pk"),
            ExpressionAttributeValues: map[string]dbtypes.AttributeValue{
                ":pk": &dbtypes.AttributeValueMemberS{Value: "u1"},
            },
        },
    )
    if err != nil {
        panic(err)
    }
    fmt.Println("items:", total)

    // 刪除
    _ = db.DeleteByPK(pk)
}
```

## 注意事項 / Notes

- `KeyTypeNumber` 的 `Value` 請傳 **string**（DynamoDB 數字以字串表示）；`KeyTypeBool` 傳 `bool`、`KeyTypeBinary` 傳 `[]byte`、`...Array` 型別傳 `[]string` 或 `[]*string`。
- `GetByPK`/`DeleteByPK` 的 Key 名稱與型別必須符合表的 key schema，否則 AWS 會回錯。
- 所有呼叫都用 `context.Background()`，表名在建構時固定。
- 需要有效 AWS 憑證與 region（見 [`e2aws.NewSession`](../README.md)）。

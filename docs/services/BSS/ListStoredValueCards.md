# ListStoredValueCards

客户可以查询已购买的储值卡列表。

- 云服务：BSS（BSS）
- 接口版本：v2
- 请求方式：`GET /v2/promotions/benefits/stored-value-cards`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --status
    required    integer    query    状态：1：可使用2：已用完
  --card_id
    optional    string    query    储值卡ID。此参数不携带或携带值为空时，不作为筛选条件。
  --limit
    optional    integer    query    查询的储值卡的数量，默认值为10。
  --offset
    optional    integer    query    偏移量，从0开始。默认值为0。 说明： offset用于分页处理，如不涉及分页，请使用默认值0。offset表示相对于满足条件的第一个数据的偏移量。如offset = 1，则返回满足条件的第二个数据至最后一个数据。例如，满足查询条件的结果共10条数据，limit取值为10，offset取值为1，则返回的数据为2~10，第一条数据不返回。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud BSS ListStoredValueCards --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BSS ListStoredValueCards --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "card_id": "value",
    "limit": 1,
    "offset": 1,
    "status": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud BSS ListStoredValueCards --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    符合查询条件的总条数。
  stored_value_cards.[N].card_id
    string    储值卡ID。
  stored_value_cards.[N].card_name
    string    储值卡名称。
  stored_value_cards.[N].status
    integer    状态： 1：可使用 2：已用完
  stored_value_cards.[N].face_value
    string    储值卡面值。
  stored_value_cards.[N].balance
    string    储值卡余额。
  stored_value_cards.[N].effective_time
    string    生效时间。 UTC时间，格式：yyyy-MM-dd'T'HH:mm:ss'Z'，如“2019-05-06T08:05:01Z”。
  stored_value_cards.[N].expire_time
    string    失效时间。 UTC时间，格式：yyyy-MM-dd'T'HH:mm:ss'Z'，如“2019-05-06T08:05:01Z”。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "stored_value_cards": [
    {
      "balance": "10000.00",
      "card_id": "userSVCId145022729",
      "card_name": "华为云储值卡10000元",
      "effective_time": "2021-12-13T01:34:52Z",
      "expire_time": "2022-07-01T01:34:52Z",
      "face_value": "10000.00",
      "status": 1
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

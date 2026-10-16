# ListSubCustomerNewTag

伙伴通过该接口可以查询客户的新客标签。

>![](public_sys-resources/icon-caution.gif) **注意：** 
>-   新客标签失效后，new\_customer\_tag会变成N，且有效期过期。
>-   客户如果没有实名认证，则新客标签为空。

- 云服务：BSS（BSS）
- 接口版本：v2
- 请求方式：`POST /v2/partners/sub-customers/new-customers-tags/batch-query`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --customer_ids.[N]
    optional    array<string>    body    客户ID列表。单个客户ID最大长度：64。 此参数不携带或携带值为空列表或携带值为null时，不作为筛选条件。
  --indirect_partner_id
    optional    string    body    云经销商ID。获取方法请参见查询云经销商列表。如果需要查询云经销商的客户新客标签，必须携带该字段。除此之外，此参数不做处理。
  --limit
    optional    integer    body    每次查询的客户数量。默认值为10。
  --offset
    optional    integer    body    偏移量，从0开始。默认值为0。  说明： offset用于分页处理，如不涉及分页，请使用默认值0。offset表示相对于满足条件的第一个数据的偏移量。如offset = 1，则返回满足条件的第二个数据至最后一个数据。 示例1，满足查询条件的结果共10条数据，limit取值为10，offset取值为1，则返回的数据为2~10，第一条数据不返回。 示例2，查询总数20条，期望每页返回10条数据，则获取第一页数据，入参offset填写0，limit填写10；获取第二页数据，入参offset填写10，limit填写10。
```

## 请求示例

1. 执行 `hcloud BSS ListSubCustomerNewTag --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BSS ListSubCustomerNewTag --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "customer_ids": [
      {}
    ],
    "indirect_partner_id": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud BSS ListSubCustomerNewTag --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  new_customer_tags.[N].customer_id
    string    客户ID。
  new_customer_tags.[N].customer_tag_type
    string    新客标签类型。 SMB：SMB新客标签。
  new_customer_tags.[N].new_customer_tag
    string    新客标签。 Y：合格新客N：非新客UNDETERMINED：未达标新客，即有新客资格但尚未成为新客
  new_customer_tags.[N].effective_time
    string    生效月份。 格式为YYYY-MM。
  new_customer_tags.[N].expire_time
    string    失效月份。 格式为YYYY-MM。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "new_customer_tags": [
    {
      "customer_id": "05377f723980d4330f06c01929ec37a0",
      "customer_tag_type": "SMB",
      "effective_time": "2022-09",
      "expire_time": "2023-04",
      "new_customer_tag": "Y"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

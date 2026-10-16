# ListConsumeSubCustomers

伙伴在伙伴销售平台可实时查询消费账期内的子客户列表，可以用于查询子客户的消费记录。

>![](public_sys-resources/icon-note.gif) **说明：** 
>若当前子客户与伙伴无关联关系，仍可查询账期内处于关联状态且有消费的子客户列表。

- 云服务：BSS（BSS）
- 接口版本：v2
- 请求方式：`POST /v2/bills/subcustomer-bills/res-fee-records/sub-customers/query`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言。中文：zh_CN英文：en_US缺省为zh_CN。
  --bill_cycle
    required    string    body    账期所在月份。 格式：YYYY-MM
  --limit
    optional    integer    body    一次查询的条数，默认值为10。
  --offset
    optional    integer    body    偏移量，从0开始。默认值为0。  说明： offset用于分页处理，如不涉及分页，请使用默认值0。offset表示相对于满足条件的第一个数据的偏移量。如offset = 1，则返回满足条件的第二个数据至最后一个数据。 例如，满足查询条件的结果共10条数据，limit取值为10，offset取值为1，则返回的数据为2~10，第一条数据不返回。
```

## 请求示例

1. 执行 `hcloud BSS ListConsumeSubCustomers --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BSS ListConsumeSubCustomers --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "bill_cycle": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud BSS ListConsumeSubCustomers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  sub_customers.[N].customer_id
    string    客户账号ID。
  total_count
    integer    结果集数量，只有成功才返回这个参数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "sub_customers": [
    {
      "customer_id": "0501ed********b50f8cc00878383140"
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

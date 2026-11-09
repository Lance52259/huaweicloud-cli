# ListConsumeSubCustomers

伙伴在伙伴销售平台可实时查询消费账期内的子客户列表，可以用于查询子客户的消费记录。

>![](public_sys-resources/icon-note.gif) **说明：** 
>若当前子客户与伙伴无关联关系，仍可查询账期内处于关联状态且有消费的子客户列表。

- 云服务：BSS（BSS）
- 接口版本：v2
- 请求方式：`POST /v2/bills/subcustomer-bills/res-fee-records/sub-customers/query`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud BSS ListConsumeSubCustomers --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BSS ListConsumeSubCustomers --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "bill_cycle": "2022-03",
    "limit": "10",
    "offset": "0"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud BSS ListConsumeSubCustomers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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

# ListEnterpriseMultiAccount

企业主账号在自建平台查询企业子账号的可回收余额。

- 云服务：BSS（BSS）
- 接口版本：v2
- 请求方式：`GET /v2/enterprises/multi-accounts/retrieve-amount`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --balance_type
    required    string    query    账户类型：BALANCE_TYPE_DEBIT：余额账户（默认）BALANCE_TYPE_CREDIT：信用账户
  --sub_customer_id
    required    string    query    企业子账户的账号ID。
  --limit
    optional    integer    query    每次查询条数，默认值为10。只有信用账户有效。
  --offset
    optional    integer    query    偏移量，默认值为0。只有信用账户有效。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud BSS ListEnterpriseMultiAccount --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BSS ListEnterpriseMultiAccount --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "balance_type": "value",
    "limit": 1,
    "offset": 1,
    "sub_customer_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud BSS ListEnterpriseMultiAccount --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    记录条数。
  amount_infos.[N].avail_retrieve_amount
    number    可回收的金额。
  amount_infos.[N].measure_id
    integer    金额单位。 1：元
  amount_infos.[N].currency
    string    币种。 CNY：人民币
  amount_infos.[N].amount
    number    账户余额（仅balance_type=信用账户时这个字段才有值）。
  amount_infos.[N].credit_amount
    number    信用额度（仅balance_type=信用账户时这个字段才有值）。
  amount_infos.[N].expire_time
    string    信用额度过期时间。 UTC时间，格式为：2016-03-28T14:45:38Z。 如果查询信用账户可回收余额的查询结果没有失效时间，表示永久有效。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "amount_infos": [
    {
      "amount": null,
      "avail_retrieve_amount": 12.21,
      "credit_amount": null,
      "currency": "CNY",
      "expire_time": null,
      "measure_id": 1
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

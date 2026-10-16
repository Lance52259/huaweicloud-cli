# ListPartnerBalances

华为云总经销商（一级经销商）可以查询关联的云经销商（二级经销商）的账户余额；云经销商伙伴可以查询自己的账户余额。

- 云服务：BSS（BSS）
- 接口版本：v2
- 请求方式：`GET /v2/accounts/partner-accounts/balances`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --indirect_partner_id
    optional    string    query    云经销商ID。获取方法请参见[查询云经销商列表](https://support.huaweicloud.com/api-bpconsole/espp_00003.html)。华为云总经销商（一级经销商）查询云经销商（二级经销商）余额时，需要携带该参数；除此之外，此参数不做处理。否则只能查询自己的账户余额。
```

## 请求示例

```bash
hcloud BSS ListPartnerBalances --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  account_balances.[N].account_id
    string    账户标识。
  account_balances.[N].account_type
    integer    账户类型： 1：余额2：信用5：奖励7：保证金8：可拨款
  account_balances.[N].amount
    number    账户余额。
  account_balances.[N].currency
    string    币种。 CNY：人民币。
  account_balances.[N].designated_amount
    number    专款专用余额。
  account_balances.[N].credit_amount
    number    总信用额度。只有account_type取值为2时，该字段才有效。
  account_balances.[N].measure_id
    integer    度量单位。 1：元。
  account_balances.[N].memo
    string    备注。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "account_balances": [
    {
      "account_id": "AT0010169C22C887F8",
      "account_type": 1,
      "amount": 100,
      "credit_amount": 0,
      "currency": "CNY",
      "designated_amount": 0,
      "measure_id": 1,
      "memo": null
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

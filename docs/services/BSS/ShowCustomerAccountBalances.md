# ShowCustomerAccountBalances

客户可以查询自身的账户余额。

客户可以登录费用中心进入“[总览](https://account.huaweicloud.com/usercenter/#/userindex/allview)”页面，在“可用额度”区域可以查询自身的账户余额。

- 云服务：BSS（BSS）
- 接口版本：v2
- 请求方式：`GET /v2/accounts/customer-accounts/balances`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud BSS ShowCustomerAccountBalances --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  account_balances.[N].account_id
    string    账户标识。
  account_balances.[N].account_type
    integer    账户类型。 1：余额2：信用5：奖励金7：保证金
  account_balances.[N].amount
    number    账户余额。
  account_balances.[N].currency
    string    币种。 CNY：人民币。
  account_balances.[N].designated_amount
    number    专款专用余额。
  account_balances.[N].credit_amount
    number    总信用额度，仅信用账户存在该字段。
  account_balances.[N].measure_id
    integer    度量单位。 1：元
  debt_amount
    number    欠款总金额。
  measure_id
    integer    度量单位。 1：元
  currency
    string    币种。 CNY：人民币。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "account_balances": [
    {
      "account_id": "AT001017264D6E9FF7",
      "account_type": 1,
      "amount": 0,
      "credit_amount": 0,
      "currency": "CNY",
      "designated_amount": 0,
      "measure_id": 1
    },
    {
      "account_id": "AT001017264D6EA084",
      "account_type": 5,
      "amount": 0,
      "credit_amount": 0,
      "currency": "CNY",
      "designated_amount": 0,
      "measure_id": 1
    }
  ],
  "currency": "CNY",
  "debt_amount": 120,
  "measure_id": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

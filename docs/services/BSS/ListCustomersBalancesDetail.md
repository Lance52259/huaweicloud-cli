# ListCustomersBalancesDetail

合作伙伴可以查询关联的代售类客户的账户余额。

伙伴登录伙伴中心查询客户余额请参见[这里](https://support.huaweicloud.com/usermanual-bpconsole/zh-cn_topic_0072435115.html)。

>![](public_sys-resources/icon-note.gif) **说明：** 
>顾问销售类客户是客户在华为云充值，合作伙伴无法调用此接口查询其账户余额。代售类客户的账户由合作伙伴拨款，所以可以查询到。

- 云服务：BSS（BSS）
- 接口版本：v2
- 请求方式：`POST /v2/accounts/customer-accounts/balances/batch-query`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --customer_infos.[N].customer_id
    required    string    body    客户账号ID。您可以调用[查询客户列表](https://support.huaweicloud.com/api-bpconsole/mc_00021.html)接口获取customer_id。
  --indirect_partner_id
    optional    string    body    云经销商ID。获取方法请参见[查询云经销商列表](https://support.huaweicloud.com/api-bpconsole/espp_00003.html)。  华为云总经销商（一级经销商）查询云经销商（二级经销商）子客户的账户余额时，需要携带该参数。除此之外，此参数不做处理。
```

## 请求示例

```bash
hcloud BSS ListCustomersBalancesDetail --cli-profile=profileName --customer_infos.[N].customer_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  customer_balances.[N].customer_id
    string    客户账号ID。
  customer_balances.[N].debt_amount
    number    客户欠款总额度。
  customer_balances.[N].amount
    number    客户可用总额度。
  customer_balances.[N].currency
    string    币种。 CNY：人民币。
  customer_balances.[N].measure_id
    integer    度量单位： 1：元
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "customer_balances": [
    {
      "amount": 1000,
      "currency": "CNY",
      "customer_id": "05377f723980d4330f06c01929ec37a0",
      "debt_amount": 0,
      "measure_id": 1
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

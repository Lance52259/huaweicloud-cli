# ShowPartnerConsumptionQuota

功能描述：合作伙伴可以查询消费配额。

- 云服务：BSSINTL（BSSINTL）
- 接口版本：v2
- 请求方式：`GET /v2/partners/credit/consumption-quota`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud BSSINTL ShowPartnerConsumptionQuota --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  consumption_quota
    string    |参数名称：总消费配额| |参数约束及描述：非必填|
  amount
    string    |参数名称：账户余额| |参数约束及描述：非必填|
  coupon_amount
    string    |参数名称：代金券余额| |参数约束及描述：非必填|
  due_amount
    string    |参数名称：应还金额| |参数约束及描述：非必填|
  unbilled_amount
    string    |参数名称：未出账预估金额| |参数约束及描述：非必填|
  used_consumption_quota
    string    |参数名称：已使用消费配额| |参数约束及描述：非必填，used_consumption_quota = due_amount + unbilled_amount - amount - coupon_amount|
  measure_id
    integer    |参数名称：金额单位| |参数约束及描述：金额单位，1：元|
  currency
    string    |参数名称：货币单位| |参数约束及描述：货币单位 |
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "amount": 10.18,
  "consumption_quota": 10000,
  "coupon_amount": 10.03,
  "currency": "USD",
  "due_amount": 500.28,
  "measure_id": 1,
  "unbilled_amount": 100.01,
  "used_consumption_quota": 580.08
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

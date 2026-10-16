# ShowCustomerExpenditureQuota

功能描述：客户可以查询自身的消费配额信息。

- 云服务：BSSINTL（BSSINTL）
- 接口版本：v2
- 请求方式：`GET /v2/accounts/customer-accounts/expenditure-quota`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud BSSINTL ShowCustomerExpenditureQuota --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  granting_amount
    number    |参数名称：消费配额| |参数约束及描述：当前授予额度，消费配额。|
  granting_amount_used
    number    |参数名称：已使用消费配额| |参数约束及描述：已使用消费配额。|
  percentage_granting_amount_used
    number    |参数名称：已使用消费配额占比| |参数约束及描述：已使用消费配额占比。|
  measure_id
    integer    |参数名称：金额的度量单位。| |参数约束及描述：1：元|
  currency
    string    |参数名称：币种。| |参数约束及描述：货币单位，USD：美元。|
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

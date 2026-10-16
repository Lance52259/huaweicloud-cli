# ShowSubCustomerBudget

功能描述：查询客户预算

- 云服务：BSSINTL（BSSINTL）
- 接口版本：v2
- 请求方式：`GET /v2/partners/sub-customers/budget`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --customer_id
    required    string    query    客户账号ID。您可以调用查询客户列表接口获取customer_id。
  --indirect_partner_id
    optional    string    query    云经销商ID。获取方法请参见查询云经销商列表。如果需要查询云经销商的子客户列表，必须携带该字段。除此之外，此参数不做处理。
```

## 请求示例

```bash
hcloud BSSINTL ShowSubCustomerBudget --cli-profile=profileName --customer_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  budget_amount
    number    初始预算金额。
  used_amount
    number    已经使用的预算。该预算存在一定的时延和误差。
  measure_id
    integer    金额单位。 1：元
  currency
    string    币种。 USD：美金
  budget_type
    string    预算模式。 MONTHLY：月度预算 PACKAGE：一次性预算
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "budget_amount": 50,
  "currency": "USD",
  "measure_id": 1,
  "used_amount": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

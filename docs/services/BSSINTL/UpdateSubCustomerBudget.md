# UpdateSubCustomerBudget

功能描述：设置客户预算

- 云服务：BSSINTL（BSSINTL）
- 接口版本：v2
- 请求方式：`POST /v2/partners/sub-customers/budget`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --budget_amount
    required    number    body    调整的目标金额。 单位：元。精确至小数点后2位。
  --customer_id
    required    string    body    客户账号ID。您可以调用查询客户列表接口获取customer_id。
  --budget_type
    optional    string    body    预算模式。MONTHLY：月度预算 PACKAGE：一次性预算，此参数不携带或携带值为null时，默认值为MONTHLY。
  --cancel_partner_frozen
    optional    string    body    是否在设置客户预算的同时解除账号冻结： 0：否1：是 默认值为0。
  --frozen_operate_type
    optional    integer    body    设置超预算时是否自动冻结。0：手工冻结 1：自动冻结，此参数不携带或携带值为null或携带值为空时，字段不生效。
  --indirect_partner_id
    optional    string    body    云经销商ID。获取方法请参见查询云经销商列表。如果需要查询云经销商的子客户列表，必须携带该字段。除此之外，此参数不做处理。
```

## 请求示例

1. 执行 `hcloud BSSINTL UpdateSubCustomerBudget --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BSSINTL UpdateSubCustomerBudget --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "budget_amount": 1,
    "budget_type": "value",
    "cancel_partner_frozen": "value",
    "customer_id": "value",
    "frozen_operate_type": 1,
    "indirect_partner_id": "value"
  }
}
```

```bash
hcloud BSSINTL UpdateSubCustomerBudget --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

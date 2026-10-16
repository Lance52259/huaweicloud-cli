# ListSubCustomerBudgetRecords

功能描述：查询客户预算调整记录

- 云服务：BSSINTL（BSSINTL）
- 接口版本：v2
- 请求方式：`GET /v2/partners/sub-customers/budget/records`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --customer_id
    required    string    query    |参数名称：客户ID| |参数的约束及描述：该参数必填，范围限制：1-64|
  --budget_type
    optional    string    query    |参数名称：预算模式| |参数的约束及描述：该参数非必填，MONTHLY：月度预算，PACKAGE：一次性预算，此参数不携带时，查询所有类型数据。此参数携带值不支持为空或者空串。|
  --indirect_partner_id
    optional    string    query    |参数名称：云经销商ID| |参数的约束及描述：该参数非必填，范围限制：0-64，如果华为云总经销商（一级经销商）需要查询云经销商的子客户预算调整记录，必须携带该字段|
  --limit
    optional    integer    query    |参数名称：每次查询的数量| |参数的约束及描述：该参数非必填，范围限制：1-100，默认值为10。|
  --offset
    optional    integer    query    |参数名称：偏移量| |参数的约束及描述：该参数非必填，范围限制：0-2147483647，从0开始，默认值为0。|
  --operation_type
    optional    string    query    |参数名称：操作类别| |参数的约束及描述：该参数非必填，SETTING：设置，DELETE：解除关联关系，此参数不携带时，查询所有类型数据。此参数携带值不支持为空或者空串。|
```

## 请求示例

1. 执行 `hcloud BSSINTL ListSubCustomerBudgetRecords --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BSSINTL ListSubCustomerBudgetRecords --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "budget_type": "value",
    "customer_id": "value",
    "indirect_partner_id": "value",
    "limit": 1,
    "offset": 1,
    "operation_type": "value"
  }
}
```

```bash
hcloud BSSINTL ListSubCustomerBudgetRecords --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    |参数名称：返回总条数。| |参数的约束及描述：范围限制：0-2147483647|
  measure_id
    integer    |参数名称：金额单位。||参数的约束及描述：范围限制：0-3。1：元|
  currency
    string    |参数名称：币种。||参数的约束及描述：范围限制：0-10。CNY：人民币，USD：美元|
  record_list.[N].budget_amount
    number    |参数名称：预算金额||参数的约束及描述：单位：元，精确至小数点后2位。范围限制:0-2147483647|
  record_list.[N].operation_type
    string    |参数名称：操作类别| |参数的约束及描述：范围限制：0-10。SETTING：设置 DELETE：解除关联关系。|
  record_list.[N].operation_time
    string    |参数名称：操作时间| |参数的约束及描述：UTC时间，格式为：yyyy-MM-ddTHH:mm:ssZ。|
  record_list.[N].operator
    string    |参数名称：操作员或系统system| |参数的约束及描述：范围限制：0-64|
  record_list.[N].budget_type
    string    |参数名称：预算模式| |参数的约束及描述：范围限制：0-10。MONTHLY：月度预算 PACKAGE：一次性预算|
  record_list.[N].partner_corp_name
    string    |参数名称：伙伴名称| |参数的约束及描述：范围限制：0-256|
  record_list.[N].partner_account_name
    string    |参数名称：伙伴账号名| |参数的约束及描述：范围限制：0-128|
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

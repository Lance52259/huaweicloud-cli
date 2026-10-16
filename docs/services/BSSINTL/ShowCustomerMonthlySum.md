# ShowCustomerMonthlySum

客户在自建平台查询自身的消费汇总账单，此账单按月汇总消费数据。

客户登录费用中心查询自身的消费汇总账单请参见[这里](https://support.huaweicloud.com/intl/zh-cn/usermanual-billing/bills-topic_0000108.html)的“查看汇总”。

- 云服务：BSSINTL（BSSINTL）
- 接口版本：v2
- 请求方式：`GET /v2/bills/customer-bills/monthly-sum`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --bill_cycle
    required    string    query    查询消费汇总数据所在的账期，东八区时间，格式为YYYY-MM。
  --enterprise_project_id
    optional    string    query    企业项目标识（企业项目ID）。default项目对应ID：0未归集（表示该云服务不支持企业项目管理能力）项目对应ID：-1其余项目对应ID获取方法请参见[如何获取企业项目ID](https://support.huaweicloud.com/usermanual-em/zh-cn_topic_0126101490.html)。此参数不携带或携带值为空时，不作为筛选条件。携带值为null时，作为筛选条件。不支持携带值为空串。
  --limit
    optional    integer    query    每次查询的数量。默认值为10。
  --method
    optional    string    query    查询方式。oneself：自身sub_customer：企业子客户all：自己和企业子客户 此参数不携带或携带值为空时，默认值为“all”，如果没有企业子客户，all的时候也是查询客户自己的数据。
  --offset
    optional    integer    query    偏移量，从0开始。默认值为0。 说明： offset用于分页处理，如不涉及分页，请使用默认值0。offset表示相对于满足条件的第一个数据的偏移量。如offset = 1，则返回满足条件的第二个数据至最后一个数据。例如，满足查询条件的结果共10条数据，limit取值为10，offset取值为1，则返回的数据为2~10，第一条数据不返回。
  --service_type_code
    optional    string    query    云服务类型编码，例如OBS的云服务类型编码为“hws.service.type.obs”。您可以调用[查询云服务类型列表](https://support.huaweicloud.com/api-oce/zh-cn_topic_0000001256679455.html)接口获取。此参数不携带或携带值为空时，不作为筛选条件。
  --sub_customer_id
    optional    string    query    企业子客户的账号ID。 说明： 如果method取值不为sub_customer，则该参数无效。如果method取值为sub_customer，则该参数不能为空。
```

## 请求示例

1. 执行 `hcloud BSSINTL ShowCustomerMonthlySum --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BSSINTL ShowCustomerMonthlySum --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "bill_cycle": "value",
    "enterprise_project_id": "value",
    "limit": 1,
    "method": "value",
    "offset": 1,
    "service_type_code": "value",
    "sub_customer_id": "value"
  }
}
```

```bash
hcloud BSSINTL ShowCustomerMonthlySum --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    总条数，必须大于等于0。
  bill_sums.[N].bill_cycle
    string    消费汇总数据所在账期，东八区时间，格式：YYYY-MM。
  bill_sums.[N].resource_type_code
    string    资源类型编码，例如ECS的VM为“hws.resource.type.vm”。您可以调用查询资源类型列表接口获取。
  bill_sums.[N].service_type_code
    string    云服务类型编码，例如OBS的云服务类型编码为“hws.service.type.obs”。您可以调用查询云服务类型列表接口获取。
  bill_sums.[N].service_type_name
    string    云服务类型名称。例如ECS的云服务类型名称为“弹性云服务器”。
  bill_sums.[N].resource_type_name
    string    资源类型名称。例如ECS的资源类型名称为“云主机”。
  bill_sums.[N].charging_mode
    integer    计费模式。 1：包年/包月3：按需10：预留实例11：节省计划
  bill_sums.[N].official_amount
    number    官网价。
  bill_sums.[N].official_discount_amount
    number    折扣金额。
  bill_sums.[N].truncated_amount
    number    抹零金额。
  bill_sums.[N].consume_amount
    number    应付金额。 应付金额=官网价-折扣金额-抹零金额
  bill_sums.[N].coupon_amount
    number    代金券金额。
  bill_sums.[N].flexipurchase_coupon_amount
    number    现金券金额，预留。
  bill_sums.[N].stored_value_card_amount
    number    储值卡金额，预留。
  bill_sums.[N].debt_amount
    number    欠费金额。即伙伴从客户账户扣费时，客户账户金额不足，欠费的金额。
  bill_sums.[N].writeoff_amount
    number    欠费核销金额。
  bill_sums.[N].cash_amount
    number    现金账户金额。
  bill_sums.[N].credit_amount
    number    信用账户金额。
  bill_sums.[N].measure_id
    integer    金额单位。 1：元
  bill_sums.[N].bill_type
    integer    账单类型。 1：消费2：退款3：调账
  bill_sums.[N].customer_id
    string    消费的客户账号ID。 如果是普通客户或者企业子客户查询消费记录，只能查询到客户自己的消费记录，且此处显示的是客户自己的客户ID。如果是企业主查询消费记录，可以查询到企业主以及企业子客户的消费记录，此处为消费的实际客户ID。如果是企业主自己的消费记录，则为企业主ID；如果是某个企业子客户的消费记录，则此处为企业子账号ID。
  bill_sums.[N].account_name
    string    |参数名称：消费的客户登录名称。| |参数约束及描述：范围限制：0-128，如果是普通客户或者企业子客户查询消费记录，只能查询到客户自己的消费记录，且此处显示的是客户自己的客户登录名称。 如果是企业主查询消费记录，可以查询到企业主以及企业子客户的消费记录，此处为消费的实际客户登录名称。如果是企业主自己的消费记录，则为企业主的客户登录名称；如果是某个企业子客户的消费记录，则此处为企业子的客户登录名称。|
  consume_amount
    number    总金额（包含退订）。
  debt_amount
    number    总欠费金额。
  coupon_amount
    number    代金券金额。
  flexipurchase_coupon_amount
    number    现金券金额，预留。
  stored_value_card_amount
    number    储值卡金额，预留。
  cash_amount
    number    现金账户金额。
  credit_amount
    number    信用账户金额。
  writeoff_amount
    number    欠费核销金额。
  measure_id
    integer    金额单位。 1：元
  currency
    string    币种。 USD：美元。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "bill_sums": [
    {
      "bill_cycle": "2020-07",
      "bill_type": 1,
      "cash_amount": 0,
      "charging_mode": 3,
      "consume_amount": 7,
      "coupon_amount": 0,
      "credit_amount": 7,
      "customer_id": "05b5fef62300d2ad0f98c00befba72c0",
      "debt_amount": 0,
      "flexipurchase_coupon_amount": 0,
      "measure_id": 1,
      "official_amount": 7,
      "official_discount_amount": 0,
      "resource_type_code": "hws.resource.type.bandwidth",
      "resource_type_name": "固定带宽",
      "service_type_code": "hws.service.type.vpc",
      "service_type_name": "虚拟私有云",
      "stored_value_card_amount": 0,
      "truncated_amount": 2.363856,
      "writeoff_amount": 0
    },
    {
      "bill_cycle": "2020-07",
      "bill_type": 1,
      "cash_amount": 0,
      "charging_mode": 3,
      "consume_amount": 2280,
      "coupon_amount": 0,
      "credit_amount": 2280,
      "customer_id": "05b5fef62300d2ad0f98c00befba72c0",
      "debt_amount": 0,
      "flexipurchase_coupon_amount": 0,
      "measure_id": 1,
      "official_amount": 3524.424,
      "official_discount_amount": 0,
      "resource_type_code": "hws.resource.type.kms",
      "resource_type_name": "用户主密钥资源",
      "service_type_code": "hws.service.type.kms",
      "service_type_name": "数据加密服务",
      "stored_value_card_amount": 0,
      "truncated_amount": 1244.424,
      "writeoff_amount": 0
    }
  ],
  "cash_amount": 1306,
  "consume_amount": 16964,
  "coupon_amount": 464,
  "credit_amount": 15194,
  "currency": "USD",
  "debt_amount": 0,
  "flexipurchase_coupon_amount": 0,
  "measure_id": 1,
  "stored_value_card_amount": 0,
  "total_count": 2,
  "writeoff_amount": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

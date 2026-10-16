# ListCustomerBillsFeeRecords

客户在自建平台查询自己的消费流水账单。

客户登录费用中心查询自己的消费流水账单请参见[这里](https://support.huaweicloud.com/usermanual-billing/bills-topic_80000001.html#bills-topic_80000001__zh-cn_topic_0000001162496407_s716e04d5d0ba4e9d9a76a8bcbfbcfe73)的“**查看流水账单**”。

- 云服务：BSS（BSS）
- 接口版本：v2
- 请求方式：`GET /v2/bills/customer-bills/fee-records`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言。zh_CN：中文 en_US：英文。默认为zh_CN：中文。
  --bill_cycle
    required    string    query    查询的流水账单所在账期，东八区时间，格式为YYYY-MM。
  --bill_date_begin
    optional    string    query    查询的流水账单的开始日期，东八区时间，格式为YYYY-MM-DD。此参数不携带或携带值为空时，不作为筛选条件。 说明： 必须和bill_cycle（即流水账单的所在账期）在同一个月。bill_date_begin和bill_date_end两个参数必须同时出现，否则仅按照bill_cycle（即流水账单的所在账期）进行查询。
  --bill_date_end
    optional    string    query    查询的流水账单的结束日期，东八区时间，格式为YYYY-MM-DD。此参数不携带或携带值为空时，不作为筛选条件。 说明： 必须和bill_cycle（即流水账单的所在账期）在同一个月。bill_date_begin和bill_date_end两个参数必须同时出现，否则仅按照bill_cycle（即流水账单的所在账期）进行查询。
  --bill_type
    optional    integer    query    账单类型。1：消费-新购 2：消费-续订 3：消费-变更 4：退款-退订 5：消费-使用 8：消费-自动续订 9：调账-补偿 14：消费-服务支持计划月末扣费 16：调账-扣费 18：消费-按月付费 20：退款-变更 23：消费-节省计划抵扣 24：退款-包年/包月转按需 25：消费-抹零补扣 103：消费-按年付费 此参数不携带或携带值为空时，不作为筛选条件。
  --charging_mode
    optional    integer    query    计费模式：1 : 包年/包月3：按需10：预留实例11：节省计划 此参数不携带或携带值为空时，不作为筛选条件。
  --enterprise_project_id
    optional    string    query    企业项目标识（企业项目ID）。default项目对应ID：0未归集（表示该云服务不支持企业项目管理能力）项目对应ID：null其余项目对应ID获取方法请参见[如何获取企业项目ID](https://support.huaweicloud.com/usermanual-em/zh-cn_topic_0126101490.html)。此参数不携带或携带值为空时，不作为筛选条件。
  --include_zero_record
    optional    boolean    query    返回是否包含应付金额为0的记录。true：包含false：不包含此参数不携带或携带值为空时，不作为筛选条件。
  --limit
    optional    integer    query    页面大小。默认值为10。
  --method
    optional    string    query    查询流水账单的方式。oneself：客户自己sub_customer：企业子客户all：客户自己和企业子客户 此参数不携带或携带值为空时，默认值为“all”，如果没有企业子客户，取值为all时查询的是客户自己的流水账单。
  --offset
    optional    integer    query    偏移量，从0开始。默认值为0。 说明： offset用于分页处理，如不涉及分页，请使用默认值0。offset表示相对于满足条件的第一个数据的偏移量。如offset = 1，则返回满足条件的第二个数据至最后一个数据。例如，满足查询条件的结果共10条数据，limit取值为10，offset取值为1，则返回的数据为2~10，第一条数据不返回。
  --provider_type
    optional    integer    query    服务商。1：华为云2：云商店为空时查询包含华为云和云商店在内的全部服务商。此参数不携带或携带值为空时，不作为筛选条件。
  --region_code
    optional    string    query    云服务区编码，例如：“cn-north-1”。具体请参见[地区和终端节点](https://developer.huaweicloud.com/endpoint)对应云服务的“区域”列的值。此参数不携带或携带值为空时，不作为筛选条件。
  --resource_type_code
    optional    string    query    资源类型编码，例如ECS的VM为“hws.resource.type.vm”。您可以调用[查询资源类型列表](https://support.huaweicloud.com/api-oce/zh-cn_topic_0000001256519451.html)接口获取。此参数不携带或携带值为空时，不作为筛选条件。
  --service_type_code
    optional    string    query    云服务类型编码，例如OBS的云服务类型编码为“hws.service.type.obs”。您可以调用[查询云服务类型列表](https://support.huaweicloud.com/api-oce/zh-cn_topic_0000001256679455.html)接口获取。此参数不携带或携带值为空时，不作为筛选条件。
  --status
    optional    integer    query    支付状态。1：已支付2：未结清3：未出账此参数不携带或携带值为空时，不作为筛选条件。
  --sub_customer_id
    optional    string    query    企业子账号ID。 说明： 如果method取值不为sub_customer，则该参数无效。如果method取值为sub_customer，则该参数不能为空。
  --trade_id
    optional    string    query    订单ID或交易ID。账单类型为1、2、3、4和8时此处为订单ID。账单类型为其它场景时此处为交易ID，为扣费维度的唯一标识。例如非月末扣费时为应收ID；月末扣费时为账单ID。此参数不携带或携带值为空时，不作为筛选条件。
```

## 请求示例

1. 执行 `hcloud BSS ListCustomerBillsFeeRecords --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BSS ListCustomerBillsFeeRecords --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "bill_cycle": "value",
    "bill_date_begin": "value",
    "bill_date_end": "value",
    "bill_type": 1,
    "charging_mode": 1,
    "enterprise_project_id": "value",
    "include_zero_record": true,
    "limit": 1,
    "method": "value",
    "offset": 1,
    "provider_type": 1,
    "region_code": "value",
    "resource_type_code": "value",
    "service_type_code": "value",
    "status": 1,
    "sub_customer_id": "value",
    "trade_id": "value"
  }
}
```

```bash
hcloud BSS ListCustomerBillsFeeRecords --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    结果集数量，只有成功才返回这个参数。
  records.[N].bill_cycle
    string    流水账单所在账期，东八区时间，格式为YYYY-MM。
  records.[N].customer_id
    string    消费的客户账号ID。 如果是普通客户或者企业子客户查询消费记录，只能查询到客户自己的消费记录，且此处显示的是客户自己的客户ID。如果是企业主查询消费记录，可以查询到企业主以及企业子客户的消费记录，此处为消费的实际客户ID。如果是企业主自己的消费记录，则为企业主ID；如果是某个企业子客户的消费记录，则此处为企业子账号ID。
  records.[N].service_type_code
    string    云服务类型编码，例如OBS的云服务类型编码为“hws.service.type.obs”。您可以调用查询云服务类型列表接口获取。
  records.[N].resource_type_code
    string    资源类型编码，例如ECS的VM为“hws.resource.type.vm”。您可以调用查询资源类型列表接口获取。
  records.[N].service_type_name
    string    云服务类型名称。例如ECS的云服务类型名称为“弹性云服务器”。
  records.[N].resource_type_name
    string    资源类型名称。例如ECS的资源类型名称为“云主机”。
  records.[N].region_code
    string    云服务区编码，例如：“cn-north-1”。具体请参见地区和终端节点对应云服务的“区域”列的值。
  records.[N].enterprise_project_id
    string    企业项目标识（企业项目ID）。 default项目对应ID：0未归集（表示该云服务不支持企业项目管理能力）项目对应ID：null其余项目对应ID获取方法请参见[如何获取企业项目ID](https://support.huaweicloud.com/usermanual-em/zh-cn_topic_0126101490.html)。
  records.[N].enterprise_project_name
    string    企业项目的名称。
  records.[N].charging_mode
    integer    计费模式。 1：包年/包月3：按需10：预留实例11：节省计划
  records.[N].consume_time
    string    消费时间。 计费模式为包年/包月和预留实例场景时为订单的支付时间。计费模式为按需场景时为话单的生/失效时间。
  records.[N].trade_time
    string    交易时间，某条消费记录对应的扣费时间。
  records.[N].provider_type
    integer    服务商。 1：华为云2：云商店
  records.[N].trade_id
    string    订单ID或交易ID，扣费维度的唯一标识。
  records.[N].id
    string    唯一标识。 该字段为预留字段。
  records.[N].bill_type
    integer    账单类型。1：消费-新购 2：消费-续订 3：消费-变更 4：退款-退订 5：消费-使用 8：消费-自动续订 9：调账-补偿 14：消费-服务支持计划月末扣费 16：调账-扣费 18：消费-按月付费 20：退款-变更 23：消费-节省计划抵扣 24：退款-包年/包月转按需 25：消费-抹零补扣 103：消费-按年付费
  records.[N].status
    integer    支付状态。 1：已支付2：未结清3：未结算
  records.[N].official_amount
    number    官网价。单位：元。  说明： official_amount = official_discount_amount + erase_amount + consume_amount
  records.[N].official_discount_amount
    number    折扣金额。单位：元。
  records.[N].erase_amount
    number    抹零金额。单位：元。
  records.[N].consume_amount
    number    应付金额，包括现金券和储值卡和代金券金额。单位：元。  说明： consume_amount的值等于cash_amount，credit_amount，coupon_amount，flexipurchase_coupon_amount，stored_value_card_amount，bonus_amount，debt_amount，writeoff_amount的总和。
  records.[N].cash_amount
    number    现金支付金额。单位：元.
  records.[N].credit_amount
    number    信用额度支付金额。单位：元。
  records.[N].coupon_amount
    number    代金券支付金额。单位：元。
  records.[N].flexipurchase_coupon_amount
    number    现金券支付金额。单位：元。
  records.[N].stored_value_card_amount
    number    储值卡支付金额。单位：元。
  records.[N].bonus_amount
    number    奖励金支付金额（奖励金已经下线，目前用于现网客户未使用完的奖励金）。单位：元。
  records.[N].debt_amount
    number    欠费金额。单位：元。  说明： 对于月结客户，欠费金额即页面上的月度结算金额。
  records.[N].writeoff_amount
    number    欠费核销金额。单位：元。
  records.[N].region_name
    string    云服务区名称，例如：“华北-北京一”。具体请参见地区和终端节点对应云服务的“区域名称”列的值。
  records.[N].account_name
    string    |参数名称：消费的客户登录名称。| |参数约束及描述：范围限制：0-128，如果是普通客户或者企业子客户查询消费记录，只能查询到客户自己的消费记录，且此处显示的是客户自己的客户登录名称。 如果是企业主查询消费记录，可以查询到企业主以及企业子客户的消费记录，此处为消费的实际客户登录名称。如果是企业主自己的消费记录，则为企业主的客户登录名称；如果是某个企业子客户的消费记录，则此处为企业子的客户登录名称。|
  currency
    string    币种。 CNY：人民币
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "currency": "CNY",
  "records": [
    {
      "bill_cycle": "2020-08",
      "bill_type": 1,
      "bonus_amount": 0,
      "cash_amount": 2.8,
      "charging_mode": 3,
      "consume_amount": 2.8,
      "consume_time": "2020-08-01T03:02:35Z-2020-08-01T15:59:59Z",
      "coupon_amount": 0,
      "credit_amount": 0,
      "customer_id": "06a2a26a7b00d5a80f5ac01d33352a60",
      "debt_amount": 0,
      "enterprise_project_id": "0",
      "enterprise_project_name": "default",
      "erase_amount": 0,
      "flexipurchase_coupon_amount": 0,
      "id": "037e8a2b-bde9-4820-9801-5f9eb5153cba_1",
      "official_amount": 2.8,
      "official_discount_amount": 0,
      "provider_type": 1,
      "region_code": "cn-north-1",
      "region_name": "华北-北京一",
      "resource_type_code": "hws.resource.type.obs",
      "service_type_code": "hws.service.type.obs",
      "status": 1,
      "stored_value_card_amount": 0,
      "trade_id": "CS1908201442ZLEPW476",
      "trade_time": "2020-08-01T03:02:35Z",
      "writeoff_amount": 0
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

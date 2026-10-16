# ListSubCustomerBillDetail

伙伴在伙伴销售平台可实时查询子客户的消费记录，了解客户的资源消耗情况。

伙伴在伙伴中心查询客户消费明细请参见[这里](https://support.huaweicloud.com/usermanual-bpconsole/zh-cn_topic_0072435155.html)。

>![](public_sys-resources/icon-note.gif) **说明：** 
>-   消费记录支持查询18个月内的记录。
>-   如果是客户经理主管来查询，只支持按照单个客户经理查询，必须输入客户经理ID。
>-   目前支持伙伴查询所有子客户（包含代售类和顾问销售类）的消费记录。

- 云服务：BSS（BSS）
- 接口版本：v2
- 请求方式：`GET /v2/bills/subcustomer-bills/res-fee-records`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言。忽略大小写，默认 zh_cn：中文 en_us：英文
  --bill_cycle
    required    string    query    账期所在月份。格式：YYYY-MM
  --customer_id
    required    string    query    客户账号ID。您可以调用[查询客户列表](https://support.huaweicloud.com/api-bpconsole/mc_00021.html)接口获取customer_id。
  --account_manager_id
    optional    string    query    客户经理标识。此参数不携带或携带值为空时，不作为筛选条件；携带值为null时，作为筛选条件；不支持携带值为空串。
  --association_type
    optional    string    query    子客户的关联类型：1：顾问销售2：代售 此参数不携带或携带值为空时，不作为筛选条件；不支持携带为null和空串。
  --bill_date_begin
    optional    string    query    查询的资源消费记录的开始日期，格式为YYYY-MM-DD。此参数不携带或携带值为空时，不作为筛选条件；不支持携带值为空串。 说明： 必须和bill_cycle（即资源的消费账期）在同一个月。bill_date_begin需小于等于bill_date_end。
  --bill_date_end
    optional    string    query    查询的资源消费记录的结束日期，格式为YYYY-MM-DD。此参数不携带或携带值为空时，不作为筛选条件；不支持携带值为空串。 说明： 必须和bill_cycle（即资源的消费账期）在同一个月。bill_date_begin和bill_date_end两个参数必须同时出现，否则仅按照bill_cycle（即资源的消费账期）进行查询。bill_date_begin需小于等于bill_date_end。
  --bill_detail_type
    optional    integer    query    账单类型。1：消费-新购 2：消费-续订 3：消费-变更 4：退款-退订 5：消费-使用 8：消费-自动续订 9：调账-补偿 14：消费-服务支持计划月末扣费 16：调账-扣费 18：消费-按月付费 20：退款-变更 23：消费-节省计划抵扣 24：退款-包年/包月转按需 25：消费-抹零补扣 103：消费-按年付费 此参数不携带或携带值为空或携带值为null时，不作为筛选条件；不支持携带值为空串。
  --charging_mode
    optional    integer    query    计费模式。1：包周期3：按需10：预留实例11：节省计划此参数不携带或携带值为空或携带为null时，默认查询所有计费模式下的消费记录；不支持携带值为空串。
  --indirect_partner_id
    optional    string    query    云经销商ID。获取方法请参见[查询云经销商列表](https://support.huaweicloud.com/api-bpconsole/espp_00003.html)。  说明： 华为云总经销商可以查询名下所有子客户消费（包括云经销商子客户）。如果是普通经销商，那么此处可以为空。如果华为云总经销商需要查询客户在云经销商关联期间的消费，需要携带该字段；除此之外，此参数不做处理。否则只能查询该客户在与自己关联期间的消费。
  --limit
    optional    integer    query    每次查询的数量限制。默认值为10。
  --offset
    optional    integer    query    偏移量，从0开始。默认值为0。 说明： offset用于分页处理，如不涉及分页，请使用默认值0。offset表示相对于满足条件的第一个数据的偏移量。如offset = 1，则返回满足条件的第二个数据至最后一个数据。例如，满足查询条件的结果共10条数据，limit取值为10，offset取值为1，则返回的数据为2~10，第一条数据不返回。
  --region_code
    optional    string    query    云服务区编码，例如：“cn-north-1”。具体请参见[地区和终端节点](https://developer.huaweicloud.com/endpoint)对应云服务的“区域”列的值。此参数不携带或携带值为空时，不作为筛选条件；携带值为空串或携带值为null时，作为筛选条件。
  --resource_id
    optional    string    query    资源标识。此参数不携带或携带值为空时，不作为筛选条件；携带值为null时，作为筛选条件；不支持携带值为空串。
  --resource_name
    optional    string    query    资源名称。此参数不携带或携带值为空时，不作为筛选条件；携带值为null时，作为筛选条件；不支持携带值为空串。
  --service_type_code
    optional    string    query    云服务类型编码，例如OBS的云服务类型编码为“hws.service.type.obs”。您可以调用[查询云服务类型列表](https://support.huaweicloud.com/api-bpconsole/zh-cn_topic_0000001256679455.html)接口获取。此参数不携带或携带值为空时，不作为筛选条件；携带值为空串或携带值为null时，作为筛选条件。
  --trade_id
    optional    string    query    订单ID或交易ID，扣费维度的唯一标识。账单类型为1，2，3，4，8和103时为订单ID。其它场景下为交易ID。非月末扣费：应收ID月末扣费：账单ID 此参数不携带或携带值为空时，不作为筛选条件；携带值为null时，作为筛选条件；不支持携带值为空串。
```

## 请求示例

1. 执行 `hcloud BSS ListSubCustomerBillDetail --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BSS ListSubCustomerBillDetail --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "account_manager_id": "value",
    "association_type": "value",
    "bill_cycle": "value",
    "bill_date_begin": "value",
    "bill_date_end": "value",
    "bill_detail_type": 1,
    "charging_mode": 1,
    "customer_id": "value",
    "indirect_partner_id": "value",
    "limit": 1,
    "offset": 1,
    "region_code": "value",
    "resource_id": "value",
    "resource_name": "value",
    "service_type_code": "value",
    "trade_id": "value"
  }
}
```

```bash
hcloud BSS ListSubCustomerBillDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    结果集数量，只有成功才返回这个参数。
  currency
    string    货币单位代码： CNY：人民币
  fee_records.[N].bill_cycle
    string    账期。 格式：YYYY-MM
  fee_records.[N].customer_id
    string    客户账号ID。
  fee_records.[N].association_type
    string    子客户的关联类型： 1：顾问销售2：代售
  fee_records.[N].service_type_code
    string    云服务类型编码，例如OBS的云服务类型编码为“hws.service.type.obs”。您可以调用查询云服务类型列表接口获取。
  fee_records.[N].resource_type_code
    string    资源类型编码，例如ECS的VM为“hws.resource.type.vm”。您可以调用查询资源类型列表接口获取。 ResourceType是CloudServiceType中的一种资源，CloudServiceType由多种ResourceType组合提供。
  fee_records.[N].service_type_name
    string    云服务类型名称。例如ECS的云服务类型名称为“弹性云服务器”。
  fee_records.[N].resource_type_name
    string    资源类型名称。例如ECS的资源类型名称为“云主机”。
  fee_records.[N].charging_mode
    integer    计费模式。 1：包周期3：按需10：预留实例11：节省计划
  fee_records.[N].trade_time
    string    交易时间，即某条消费记录对应的扣费时间。 示例：2020-11-17T06:43:38Z
  fee_records.[N].trade_id
    string    订单ID或交易ID，扣费维度的唯一标识。 账单类型为1，2，3，4，8和103时为订单ID。其它场景下为交易ID。非月末扣费：应收ID月末扣费：账单ID
  fee_records.[N].id
    string    唯一标识。
  fee_records.[N].bill_detail_type
    integer    账单类型。1：消费-新购 2：消费-续订 3：消费-变更 4：退款-退订 5：消费-使用 8：消费-自动续订 9：调账-补偿 14：消费-服务支持计划月末扣费 16：调账-扣费 18：消费-按月付费 20：退款-变更 23：消费-节省计划抵扣 24：退款-包年/包月转按需 25：消费-抹零补扣 103：消费-按年付费
  fee_records.[N].resource_id
    string    资源ID。
  fee_records.[N].resource_name
    string    资源名称。
  fee_records.[N].product_spec_desc
    string    产品的规格描述。
  fee_records.[N].region_code
    string    云服务区编码，例如：“cn-north-1”。具体请参见地区和终端节点对应云服务的“区域”列的值。
  fee_records.[N].product_id
    string    产品ID。
  fee_records.[N].product_name
    string    产品名称。
  fee_records.[N].resource_tag
    string    资源标签。
  fee_records.[N].consume_time
    string    消费时间。 包周期和预留实例订购场景下为订单支付时间；按需场景下为话单生失效时间。 格式：YYYY-MM-DDThh:mm:ssZ
  fee_records.[N].usage_type
    string    资源使用量的类型，您可以调用查询使用量类型列表接口获取。
  fee_records.[N].usage_amount
    number    资源的使用量。
  fee_records.[N].usage_measure_id
    integer    资源使用量的度量单位，您可以调用查询度量单位列表接口获取。
  fee_records.[N].free_resource_usage
    number    套餐内使用量。
  fee_records.[N].free_resource_measure_id
    integer    套餐内使用量的度量单位，您可以调用查询度量单位列表接口获取。
  fee_records.[N].ri_usage
    number    预留实例使用量。
  fee_records.[N].ri_usage_measure_id
    integer    预留实例使用量单位。
  fee_records.[N].official_amount
    number    官网价。
  fee_records.[N].official_discount_amount
    number    对应官网价折扣金额。
  fee_records.[N].payment_amount
    number    应付金额。
  fee_records.[N].cash_amount
    number    现金支付金额。
  fee_records.[N].credit_amount
    number    信用额度支付金额。
  fee_records.[N].coupon_amount
    number    代金券支付金额。
  fee_records.[N].flexipurchase_coupon_amount
    number    现金券支付金额。
  fee_records.[N].stored_value_card_amount
    number    储值卡支付金额。
  fee_records.[N].debt_amount
    number    欠费金额。
  fee_records.[N].writeoff_amount
    number    欠费核销金额。
  fee_records.[N].period_type
    integer    周期类型： 19：年20：月24：天25：小时5：一次性
  fee_records.[N].account_manager_id
    string    客户经理标识。
  fee_records.[N].partner_id
    string    关联的经销商ID。
  fee_records.[N].region_name
    string    云服务区名称，例如：“华北-北京一”。具体请参见地区和终端节点对应云服务的“区域名称”列的值。
  fee_records.[N].sub_service_type_code
    string    整机的子云服务的自身的云服务类型编码。
  fee_records.[N].sub_service_type_name
    string    整机的子云服务的自身的云服务类型名称。
  fee_records.[N].sub_resource_type_code
    string    整机的子云服务的自身的资源类型编码。
  fee_records.[N].sub_resource_type_name
    string    整机的子云服务的自身的资源类型名称。
  fee_records.[N].sub_resource_id
    string    整机的子云服务的自身的资源ID，资源标识。（如果为预留实例，则为预留实例标识）
  fee_records.[N].sub_resource_name
    string    整机的子云服务的自身的资源名称，资源标识。（如果为预留实例，则为预留实例标识）
  fee_records.[N].period_num
    number    周期数量，该参数非必填
  fee_records.[N].enterprise_project_id
    string    企业项目标识（企业项目ID），该参数非必填，最大长度：64
  fee_records.[N].order_type
    integer    订单类型，该参数非必填，1：开通 2：续订 3：变更 4：退订 10：包年/包月转按需 11：按需转包年/包月 13：试用 14：转商用 15：费用调整
  fee_records.[N].payment_type
    string    付款方式，节省计划和预留实例有值。枚举值：ALL_UPFRONT：全预付；PARTIAL_UPFRONT：部分预付；NO_UPFRONT：零预付
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "currency": "CNY",
  "fee_records": [
    {
      "account_manager_id": "lvjingjing003",
      "association_type": "1",
      "bill_cycle": "2020-11",
      "bill_detail_type": 12,
      "cash_amount": 0,
      "charging_mode": 10,
      "consume_time": "2020-09-30T16:00:00Z|2020-10-31T16:00:00Z",
      "coupon_amount": 0,
      "credit_amount": 0,
      "customer_id": "0501ed039b80d5b50f8cc00878383140",
      "debt_amount": 22320,
      "enterprise_project_id": 0,
      "flexipurchase_coupon_amount": 0,
      "free_resource_measure_id": 0,
      "free_resource_usage": null,
      "id": "037e8a2b-bd******-5f9eb5153cba_1",
      "official_amount": 22320,
      "official_discount_amount": 0,
      "order_type": 1,
      "partner_id": "759b663910034f4c8f53e4cda1ea06c5",
      "payment_amount": 22320,
      "payment_type": "ALL_UPFRONT",
      "period_num": 1,
      "period_type": 25,
      "product_id": "23268f5406324c198b1b1434d5ecd6fd",
      "product_name": "RI产品-m1.medium.linux",
      "product_spec_desc": "m3型1核8G云主机Linux ",
      "region_code": "cn-north-1",
      "region_name": "华北-北京一",
      "resource_id": "01154-145400057-0",
      "resource_name": null,
      "resource_tag": null,
      "resource_type_code": "hws.resource.type.vm",
      "ri_usage": null,
      "ri_usage_measure_id": 0,
      "service_type_code": "hws.service.type.ec2",
      "stored_value_card_amount": 0,
      "sub_resource_id": null,
      "sub_resource_name": null,
      "sub_resource_type_code": null,
      "sub_resource_type_name": null,
      "sub_service_type_code": null,
      "sub_service_type_name": null,
      "trade_id": "ss20200424zero01",
      "trade_time": "2020-11-16T15:59:59Z",
      "usage_amount": null,
      "usage_measure_id": 0,
      "usage_type": null,
      "writeoff_amount": null
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

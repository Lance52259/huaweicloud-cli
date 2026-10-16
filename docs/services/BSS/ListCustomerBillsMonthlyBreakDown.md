# ListCustomerBillsMonthlyBreakDown

客户可以查询指定月份的月度摊销成本。当前仅支持查询近18个月的摊销成本。摊销成本计算规则请参见[成本摊销规则](https://support.huaweicloud.com/usermanual-cost/costcenter_000002_01.html)。

客户可查询的数据范围同成本中心提供的[数据范围](https://support.huaweicloud.com/usermanual-cost/costcenter_0000004.html)一致。

客户登录成本中心导出成本明细请参见[导出成本明细数据](https://support.huaweicloud.com/usermanual-cost/costcenter_000002_03.html)。

>![](public_sys-resources/icon-note.gif) **说明：** 
>该接口仅面向已开通成本中心的客户开放。如何开启成本中心请参见[这里](https://support.huaweicloud.com/usermanual-cost/costcenter_000004.html)。

- 云服务：BSS（BSS）
- 接口版本：v2
- 请求方式：`GET /v2/costs/cost-analysed-bills/monthly-breakdown`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言。en_US：英文。zh_CN：中文
  --shared_month
    required    string    query    查询分摊成本的月份，东八区时间，格式：YYYY-MM。
  --bill_type
    optional    integer    query    账单类型。1：消费-新购 2：消费-续订 3：消费-变更 4：退款-退订 5：消费-使用 8：消费-自动续订 9：调账-补偿 14：消费-服务支持计划月末扣费 16：调账-扣费 18：消费-按月付费 20：退款-变更 23：消费-节省计划抵扣 24：退款-包年/包月转按需 25：消费-抹零补扣 103：消费-按年付费 此参数不携带或携带值为空时，不作为筛选条件。
  --charging_mode
    optional    integer    query    计费模式。1：包年/包月3：按需10：预留实例11：节省计划此参数不携带或携带值为空时，不作为筛选条件。
  --enterprise_project_id
    optional    string    query    企业项目标识（企业项目ID）。default项目对应ID：0未归集（表示该云服务不支持企业项目管理能力）项目对应ID：null其余项目对应ID获取方法请参见[如何获取企业项目ID](https://support.huaweicloud.com/usermanual-em/zh-cn_topic_0126101490.html)。此参数不携带或携带值为空时，不作为筛选条件。
  --limit
    optional    integer    query    每次查询的数量限制。默认值为10。
  --method
    optional    string    query    查询资源消费记录的方式。oneself：客户自己sub_customer：企业子客户all：客户自己和企业子客户默认为all，如果没有企业子客户，取值为all时查询的是客户自己的资源消费记录。此参数不携带，不作为筛选条件。
  --offset
    optional    integer    query    偏移量，从0开始。默认值为0。 说明： offset用于分页处理，如不涉及分页，请使用默认值0。offset表示相对于满足条件的第一个数据的偏移量。如offset = 1，则返回满足条件的第二个数据至最后一个数据。例如，满足查询条件的结果共10条数据，limit取值为10，offset取值为1，则返回的数据为2~10，第一条数据不返回。
  --region_code
    optional    string    query    云服务区编码，例如：“cn-north-1”。具体请参见[地区和终端节点](https://developer.huaweicloud.com/endpoint)对应云服务的“区域”列的值。此参数不携带或携带值为空时，不作为筛选条件。
  --resource_id
    optional    string    query    资源ID。此参数不携带或携带值为空时，不作为筛选条件。
  --resource_name
    optional    string    query    资源名称。此参数不携带或携带值为空时，不作为筛选条件。
  --resource_type_code
    optional    string    query    资源类型编码，例如ECS的VM为“hws.resource.type.vm”。您可以调用[查询资源类型列表](https://support.huaweicloud.com/api-oce/zh-cn_topic_0000001256519451.html)接口获取。此参数不携带或携带值为空时，不作为筛选条件；携带值为空串时，作为筛选条件。
  --service_type_code
    optional    string    query    云服务类型编码，例如OBS的云服务类型编码为“hws.service.type.obs”。您可以调用[查询云服务类型列表](https://support.huaweicloud.com/api-oce/zh-cn_topic_0000001256679455.html)接口获取。此参数不携带或携带值为空时，不作为筛选条件；携带值为空串时，作为筛选条件。
  --sub_customer_id
    optional    string    query    企业子账号ID。此参数不携带或携带值为空或携带值为空串时，不作为筛选条件。 说明： 如果method取值不为sub_customer，则该参数无效。如果method取值为sub_customer，则该参数不能为空。
```

## 请求示例

1. 执行 `hcloud BSS ListCustomerBillsMonthlyBreakDown --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BSS ListCustomerBillsMonthlyBreakDown --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "bill_type": 1,
    "charging_mode": 1,
    "enterprise_project_id": "value",
    "limit": 1,
    "method": "value",
    "offset": 1,
    "region_code": "value",
    "resource_id": "value",
    "resource_name": "value",
    "resource_type_code": "value",
    "service_type_code": "value",
    "shared_month": "value",
    "sub_customer_id": "value"
  }
}
```

```bash
hcloud BSS ListCustomerBillsMonthlyBreakDown --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  currency
    string    货币单位代码： CNY：人民币
  total_count
    integer    结果集数量，只有成功才返回这个参数。
  details.[N].shared_month
    string    查询分摊成本的月份。 格式为YYYY-MM，按照东八区时间截取。
  details.[N].bill_cycle
    string    账期。 格式：YYYY-MM。按照东八区时间截取。
  details.[N].bill_type
    integer    账单类型。1：消费-新购 2：消费-续订 3：消费-变更 4：退款-退订 5：消费-使用 8：消费-自动续订 9：调账-补偿 14：消费-服务支持计划月末扣费 16：调账-扣费 18：消费-按月付费 20：退款-变更 23：消费-节省计划抵扣 24：退款-包年/包月转按需 25：消费-抹零补扣 103：消费-按年付费
  details.[N].customer_id
    string    消费的客户账号ID。 如果是普通客户或者企业子查询消费记录，只能查询到自身的消费记录，则这个地方显示的是自身的客户ID。如果是企业主查询消费记录，可以查询到自身以及企业子的消费记录，这个地方是消费的实际客户ID，如果是企业主自身消费，为企业主ID，如果这条消费记录是某个企业子客户的消费，这个地方的ID是企业子账号ID。
  details.[N].region_code
    string    云服务区编码，例如：“cn-north-1”。具体请参见地区和终端节点对应云服务的“区域”列的值。
  details.[N].region_name
    string    云服务区名称，例如：“华北-北京一”。具体请参见地区和终端节点对应云服务的“区域名称”列的值。
  details.[N].service_type_code
    string    云服务类型编码，例如OBS的云服务类型编码为“hws.service.type.obs”。您可以调用查询云服务类型列表接口获取。
  details.[N].resource_type_code
    string    资源类型编码，例如ECS的VM为“hws.resource.type.vm”。您可以调用查询资源类型列表接口获取。
  details.[N].service_type_name
    string    云服务类型名称。例如ECS的云服务类型名称为“弹性云服务器”。
  details.[N].resource_type_name
    string    资源类型名称。例如ECS的资源类型名称为“云主机”。
  details.[N].effective_time
    string    费用对应的资源使用的开始时间，按需有效，包年/包月该字段保留。
  details.[N].expire_time
    string    费用对应的资源使用的结束时间，按需有效，包年/包月该字段保留。
  details.[N].resource_id
    string    资源ID。
  details.[N].resource_name
    string    资源名称。
  details.[N].resource_tag
    string    资源标签。
  details.[N].product_spec_desc
    string    产品的规格描述。
  details.[N].enterprise_project_id
    string    企业项目标识（企业项目ID）。 default项目对应ID：0未归集（表示该云服务不支持企业项目管理能力）项目对应ID：null其余项目对应ID获取方法请参见[如何获取企业项目ID](https://support.huaweicloud.com/usermanual-em/zh-cn_topic_0126101490.html)。
  details.[N].enterprise_project_name
    string    企业项目的名称。
  details.[N].charging_mode
    integer    计费模式。 1：包年/包月3：按需10：预留实例11：节省计划
  details.[N].order_id
    string    订单ID。  说明： 包年/包月资源的使用记录才有该字段，按需资源则为空。
  details.[N].period_type
    integer    周期类型。 19：年20：月24：天25：小时5：一次性
  details.[N].usage_type
    string    资源使用量的类型，您可以调用查询使用量类型列表接口获取。
  details.[N].usage
    number    资源的使用量。
  details.[N].usage_measure_id
    integer    资源使用量的度量单位，您可以调用查询度量单位列表接口获取。
  details.[N].free_resource_usage
    number    套餐内使用量。
  details.[N].free_resource_measure_id
    integer    套餐内使用量的度量单位，您可以调用查询度量单位列表接口获取。
  details.[N].ri_usage
    number    预留实例使用量。
  details.[N].ri_usage_measure_id
    integer    预留实例使用量单位。
  details.[N].consume_amount
    number    消费金额（应付金额）。 消费金额=期初已分摊金额+当月分摊金额+期末未分摊金额
  details.[N].past_months_amortized_amount
    number    期初已分摊金额。  说明： 包周期和预留实例预付时有效；计费类型为按需，预留实例为按时计费时该值为0。
  details.[N].current_month_amortized_amount
    number    当月分摊金额。 当月分摊金额=现金分摊金额+信用额度分摊金额+代金券分摊金额+现金券分摊金额+储值卡分摊金额+奖励金分摊金额
  details.[N].future_months_amortized_amount
    number    期末未分摊金额。月度成本分摊时，当月以后还未分摊的金额。  说明： 包周期和预留实例预付时有效；计费类型为按需，预留实例为按时计费时该值为0。
  details.[N].amortized_cash_amount
    number    月度成本分摊时，当月已分摊金额中包含的现金金额。
  details.[N].amortized_credit_amount
    number    月度成本分摊时，当月已分摊金额中包含的信用额度分摊金额。
  details.[N].amortized_coupon_amount
    number    月度成本分摊时，当月已分摊金额中包含的代金券分摊金额。
  details.[N].amortized_flexipurchase_coupon_amount
    number    月度成本分摊时，当月已分摊金额中包含的现金券分摊金额。
  details.[N].amortized_stored_value_card_amount
    number    月度成本分摊时，当月已分摊金额中包含的储值卡分摊金额。
  details.[N].amortized_bonus_amount
    number    月度成本分摊时，当月已分摊金额中包含的奖励金分摊金额（用于现网未清干净的奖励金）。
  details.[N].sub_service_type_code
    string    整机的子云服务的自身的云服务类型编码。
  details.[N].sub_service_type_name
    string    整机的子云服务的自身的云服务类型名称。
  details.[N].sub_resource_type_code
    string    整机的子云服务的自身的资源类型编码。
  details.[N].sub_resource_type_name
    string    整机的子云服务的自身的资源类型名称。
  details.[N].sub_resource_id
    string    整机的子云服务的自身的资源ID，资源标识。（如果为预留实例，则为预留实例标识）
  details.[N].sub_resource_name
    string    整机的子云服务的自身的资源名称，资源标识。（如果为预留实例，则为预留实例标识）
  details.[N].effective_tag_pairs.[N].tag_key
    string    标签key。
  details.[N].effective_tag_pairs.[N].tag_value
    string    标签value。
  details.[N].cost_unit_pairs.[N].cost_unit_name
    string    成本单元名称。
  details.[N].cost_unit_pairs.[N].cost_unit_rule_value
    string    成本单元规则值。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "currency": "CNY",
  "details": [
    {
      "amortized_bonus_amount": 0,
      "amortized_cash_amount": 1.12,
      "amortized_coupon_amount": 0,
      "amortized_credit_amount": 0,
      "amortized_flexipurchase_coupon_amount": 0,
      "amortized_stored_value_card_amount": 0,
      "bill_cycle": "2021-02",
      "bill_type": 4,
      "charging_mode": 1,
      "consume_amount": 3,
      "current_month_amortized_amount": 1.12,
      "customer_id": "07fe28********8d0f26c0129657a4a0",
      "effective_time": "2020-03-12T11:39:52Z",
      "enterprise_project_id": "0",
      "enterprise_project_name": "default",
      "expire_time": "2020-04-12T15:59:59Z",
      "free_resource_measure_id": null,
      "free_resource_usage": 0,
      "future_months_amortized_amount": 0,
      "order_id": "CS2003********3TZ",
      "past_months_amortized_amount": 1.88,
      "period_type": 20,
      "product_spec_desc": null,
      "region_code": "cn-north-4",
      "region_name": "CN North-Beijing4",
      "resource_id": "b3caab6a-6669-4bfd-95c0-14fc****303a",
      "resource_name": "volume-5d41",
      "resource_tag": null,
      "resource_type_code": "hws.resource.type.volume",
      "ri_usage": null,
      "ri_usage_measure_id": null,
      "service_type_code": "hws.service.type.ebs",
      "shared_month": "2021-02",
      "sub_resource_id": null,
      "sub_resource_name": null,
      "sub_resource_type_code": null,
      "sub_resource_type_name": null,
      "sub_service_type_code": null,
      "sub_service_type_name": null,
      "usage": 0,
      "usage_measure_id": null,
      "usage_type": "duration"
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

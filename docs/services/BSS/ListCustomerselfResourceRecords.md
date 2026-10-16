# ListCustomerselfResourceRecords

客户在自建平台查询每个资源的消费明细数据。

客户登录费用中心查询资源消费记录请参见[这里](https://support.huaweicloud.com/usermanual-billing/bills_topic_100000061.html)。

- 云服务：BSS（BSS）
- 接口版本：v2
- 请求方式：`GET /v2/bills/customer-bills/res-fee-records`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言：中文：zh_CN 英文：en_US。缺省为zh_CN
  --cycle
    required    string    query    查询的资源消费记录所在账期，东八区时间，格式：YYYY-MM。
  --bill_date_begin
    optional    string    query    查询的资源消费记录的开始日期，东八区时间，格式为YYYY-MM-DD。此参数不携带或携带值为空或携带值为空串时，默认值取cycle月份的第一天。 说明： 必须和cycle（即资源的消费账期）在同一个月。bill_date_begin和bill_date_end两个参数必须同时出现，否则仅按照cycle（即资源的消费账期）进行查询。按账期类型统计时字段不生效。
  --bill_date_end
    optional    string    query    查询的资源消费记录的结束日期，东八区时间，格式为YYYY-MM-DD。此参数不携带或携带值为空或携带值为空串时，默认值取cycle月份的最后一天。 说明： 必须和cycle（即资源的消费账期）在同一个月。bill_date_begin和bill_date_end两个参数必须同时出现，否则仅按照cycle（即资源的消费账期）进行查询。按账期类型统计时字段不生效。
  --bill_type
    optional    integer    query    账单类型。1：消费-新购 2：消费-续订 3：消费-变更 4：退款-退订 5：消费-使用 8：消费-自动续订 9：调账-补偿 14：消费-服务支持计划月末扣费 16：调账-扣费 18：消费-按月付费 20：退款-变更 23：消费-节省计划抵扣 24：退款-包年/包月转按需 25：消费-抹零补扣 103：消费-按年付费 此参数不携带或携带值为空时，不作为筛选条件。
  --charge_mode
    optional    string    query    计费模式。1：包年/包月3：按需10：预留实例11：节省计划 此参数不携带时，不作为筛选条件；不支持携带值为空或携带值为空串或携带值为null。
  --cloud_service_type
    optional    string    query    云服务类型编码，例如OBS的云服务类型编码为“hws.service.type.obs”。您可以调用[查询云服务类型列表](https://support.huaweicloud.com/api-oce/zh-cn_topic_0000001256679455.html)接口获取。此参数不携带时，不作为筛选条件；携带值为空或携带值为空串时，作为筛选条件。
  --enterprise_project_id
    optional    string    query    企业项目标识（企业项目ID）。default项目对应ID：0未归集（表示该云服务不支持企业项目管理能力）项目对应ID：null其余项目对应ID获取方法请参见[如何获取企业项目ID](https://support.huaweicloud.com/usermanual-em/zh-cn_topic_0126101490.html)。此参数不携带时，不作为筛选条件；携带值为空或携带值为空串时，作为筛选条件。
  --include_zero_record
    optional    boolean    query    返回是否包含应付金额为0的记录。true：包含false：不包含 此参数不携带或携带值为空时，不作为筛选条件。
  --limit
    optional    integer    query    每次查询的数量限制。默认值为10。
  --method
    optional    string    query    查询资源消费记录的方式。oneself：客户自己sub_customer：企业子客户all：客户自己和企业子客户 此参数不携带或携带值为空时，默认值为“all”，如果没有企业子客户，取值为all时查询的是客户自己的资源消费记录。
  --offset
    optional    integer    query    偏移量，从0开始。默认值为0。 说明： offset用于分页处理，如不涉及分页，请使用默认值0。offset表示相对于满足条件的第一个数据的偏移量。如offset = 1，则返回满足条件的第二个数据至最后一个数据。例如，满足查询条件的结果共10条数据，limit取值为10，offset取值为1，则返回的数据为2~10，第一条数据不返回。
  --region
    optional    string    query    云服务区编码，例如：“cn-north-1”。具体请参见[地区和终端节点](https://developer.huaweicloud.com/endpoint)对应云服务的“区域”列的值。此参数不携带时，不作为筛选条件；携带值为空或携带值为空串时，作为筛选条件。
  --resource_id
    optional    string    query    资源ID。此参数不携带时，不作为筛选条件；携带值为空或携带值为空串时，作为筛选条件。
  --statistic_type
    optional    integer    query    统计类型。1：按账期 2：按天 3：按明细。该参数不携带或携带值为空时，取默认值3。
  --sub_customer_id
    optional    string    query    企业子账号ID。此参数携带值为空串时，不作为筛选条件。 说明： 如果method取值不为sub_customer，则该参数无效。如果method取值为sub_customer，则该参数不能为空。
  --trade_id
    optional    string    query    订单ID或交易ID。账单类型为1、2、3、4和8时此处为订单ID。账单类型为其它场景时此处为交易ID，为扣费维度的唯一标识。例如非月末扣费时为应收ID；月末扣费时为账单ID。此参数不携带时，不作为筛选条件；携带值为空或携带值为空串时，作为筛选条件。
```

## 请求示例

1. 执行 `hcloud BSS ListCustomerselfResourceRecords --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BSS ListCustomerselfResourceRecords --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "bill_date_begin": "value",
    "bill_date_end": "value",
    "bill_type": 1,
    "charge_mode": "value",
    "cloud_service_type": "value",
    "cycle": "value",
    "enterprise_project_id": "value",
    "include_zero_record": true,
    "limit": 1,
    "method": "value",
    "offset": 1,
    "region": "value",
    "resource_id": "value",
    "statistic_type": 1,
    "sub_customer_id": "value",
    "trade_id": "value"
  }
}
```

```bash
hcloud BSS ListCustomerselfResourceRecords --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  fee_records.[N].bill_date
    string    资源消费记录的日期。 格式：YYYY-MM-DD。按照东八区时间截取。
  fee_records.[N].bill_type
    integer    账单类型。1：消费-新购 2：消费-续订 3：消费-变更 4：退款-退订 5：消费-使用 8：消费-自动续订 9：调账-补偿 14：消费-服务支持计划月末扣费 16：调账-扣费 18：消费-按月付费 20：退款-变更 23：消费-节省计划抵扣 24：退款-包年/包月转按需 25：消费-抹零补扣 103：消费-按年付费
  fee_records.[N].customer_id
    string    消费的客户账号ID。 如果是普通客户或者企业子查询消费记录，只能查询到自身的消费记录，则这个地方显示的是自身的客户ID如果是企业主查询消费记录，可以查询到自身以及企业子的消费记录，这个地方是消费的实际客户ID，如果是企业主自身消费，为企业主ID，如果这条消费记录是某个企业子客户的消费，这个地方的ID是企业子账号ID。
  fee_records.[N].region
    string    云服务区编码，例如：“cn-north-1”。具体请参见地区和终端节点对应云服务的“区域”列的值。
  fee_records.[N].region_name
    string    云服务区名称，例如：“华北-北京一”。具体请参见地区和终端节点对应云服务的“区域名称”列的值。
  fee_records.[N].cloud_service_type
    string    云服务类型编码，例如OBS的云服务类型编码为“hws.service.type.obs”。您可以调用查询云服务类型列表接口获取。
  fee_records.[N].resource_type
    string    资源类型编码，例如ECS的VM为“hws.resource.type.vm”。您可以调用查询资源类型列表接口获取。
  fee_records.[N].cloud_service_type_name
    string    云服务类型名称。例如ECS的云服务类型名称为“弹性云服务器”。
  fee_records.[N].resource_type_name
    string    资源类型名称。例如ECS的资源类型名称为“云主机”。
  fee_records.[N].effective_time
    string    费用对应的资源使用的开始时间，按需有效，包年/包月该字段保留。
  fee_records.[N].expire_time
    string    费用对应的资源使用的结束时间，按需有效，包年/包月该字段保留。
  fee_records.[N].resource_id
    string    资源ID。
  fee_records.[N].resource_name
    string    资源名称。
  fee_records.[N].resource_tag
    string    资源标签。
  fee_records.[N].product_id
    string    产品ID。
  fee_records.[N].product_name
    string    产品名称。
  fee_records.[N].product_spec_desc
    string    产品的规格描述。
  fee_records.[N].sku_code
    string    SKU编码，在账单中唯一标识一个资源的规格。
  fee_records.[N].spec_size
    number    产品的实例大小，仅线性产品有效。  说明： 线性产品是指订购时需要指定大小的产品。例如硬盘在订购时需选择10G、20G等不同大小规格。
  fee_records.[N].spec_size_measure_id
    integer    产品实例大小的单位，仅线性产品有该字段。 您可以调用查询度量单位列表接口获取。
  fee_records.[N].trade_id
    string    订单ID或交易ID，扣费维度的唯一标识。
  fee_records.[N].id
    string    唯一标识。 按账期类型统计时不返回唯一标识。
  fee_records.[N].trade_time
    string    交易时间。
  fee_records.[N].enterprise_project_id
    string    企业项目标识（企业项目ID）。 default项目对应ID：0未归集（表示该云服务不支持企业项目管理能力）项目对应ID：null其余项目对应ID获取方法请参见[如何获取企业项目ID](https://support.huaweicloud.com/usermanual-em/zh-cn_topic_0126101490.html)。
  fee_records.[N].enterprise_project_name
    string    企业项目的名称。
  fee_records.[N].charge_mode
    string    计费模式。 1：包年/包月3：按需10：预留实例11：节省计划
  fee_records.[N].order_id
    string    订单ID。  说明： 包年/包月资源的使用记录才有该字段，按需资源则为空。
  fee_records.[N].period_type
    string    周期类型： 19：年20：月24：天25：小时5：一次性
  fee_records.[N].usage_type
    string    资源使用量的类型，您可以调用查询使用量类型列表接口获取。
  fee_records.[N].usage
    number    资源的使用量。  说明： 查询包周期资源，不返回资源的使用量。
  fee_records.[N].usage_measure_id
    integer    资源使用量的度量单位，您可以调用查询度量单位列表接口获取。  说明： 查询包周期资源，不返回资源使用量的度量单位。
  fee_records.[N].free_resource_usage
    number    套餐内使用量。
  fee_records.[N].free_resource_measure_id
    integer    套餐内使用量的度量单位，您可以调用查询度量单位列表接口获取。
  fee_records.[N].ri_usage
    number    预留实例使用量。
  fee_records.[N].ri_usage_measure_id
    integer    预留实例使用量单位。
  fee_records.[N].unit_price
    number    产品的单价。 按需产品的单价，只有简单定价，不分档的场景会返回。 包周期产品的单价，只有包周期的如下场景会返回：包周期订购/续订/降配/升配/扩容简单定价，不分档 预留实例的单价，只有如下场景下会返回：订购/续订/降配/升配/扩容/按时计费简单定价，不分档  说明： 当statistic_type入参为1，按账期，查询包周期产品时，不返回单价。
  fee_records.[N].unit
    string    产品的单价单位。 线性产品的单价单位为“元/{线性单位}/月”或“元/{线性单位}/小时”等。非线性产品的单价单位为“元/月”或“元/小时”等。  说明： “线性单位”为线性产品（即订购时需要指定大小的产品）的大小的单位，比如硬盘的线性单位为GB，带宽的线性单位为Mbps。当statistic_type入参为1，按账期，查询包周期产品时，不返回单价单位。
  fee_records.[N].official_amount
    number    官网价，华为云商品在官网上未叠加应用商务折扣、促销折扣等优惠的销售价格。
  fee_records.[N].discount_amount
    number    优惠金额，用户使用云服务享受折扣优惠如商务折扣、伙伴授予折扣以及促销优惠等减免的金额。
  fee_records.[N].amount
    number    应付金额，用户使用云服务享受折扣优惠后需要支付的费用金额，包括现金券和储值卡和代金券金额，精确到小数点后2位。  说明： amount的值等于cash_amount，credit_amount，coupon_amount，flexipurchase_coupon_amount，stored_card_amount，bonus_amount，debt_amount，adjustment_amount的总和。
  fee_records.[N].cash_amount
    number    现金支付金额。
  fee_records.[N].credit_amount
    number    信用额度支付金额。
  fee_records.[N].coupon_amount
    number    代金券支付金额。
  fee_records.[N].flexipurchase_coupon_amount
    number    现金券支付金额。
  fee_records.[N].stored_card_amount
    number    储值卡支付金额。
  fee_records.[N].bonus_amount
    number    奖励金支付金额（用于现网客户未使用完的奖励金）。
  fee_records.[N].debt_amount
    number    欠费金额。
  fee_records.[N].adjustment_amount
    number    欠费核销金额。
  fee_records.[N].measure_id
    integer    金额单位。 1：元
  fee_records.[N].formula
    string    实付金额计算公式。当前只包含如下场景： 按需非线性定价{使用量}【使用量】/{单位转化率}【单位转换】*{单价}【单价】-{优惠金额}【优惠金额】-{抹零金额}【抹零金额】-{代金券抵扣}【代金券抵扣】 按需线性定价{使用量}【使用量】/{单位转化率}【单位转换】*{线性大小}【规格】*{单价}【单价】-{优惠金额}【优惠金额】-{抹零金额}【抹零金额】-{代金券抵扣}【代金券抵扣】 包年包月新购和续订非线性定价{周期数}【周期数】/{周期转化率}【周期转换】*{单价}【单价】-{优惠金额}【优惠金额】-{代金券抵扣}【代金券抵扣】 包年包月新购和续订线性定价{周期数}【周期数】/{周期转化率}【周期转换】*{线性大小}【规格】*{单价}【单价】-{优惠金额}【优惠金额】-{代金券抵扣}【代金券抵扣】 包年包月（一次性）新购和续订非线性定价{单价}【单价】-{优惠金额}【优惠金额】-{代金券抵扣}【代金券抵扣】 包年包月（一次性）新购和续订线性定价{线性大小}【规格】*{单价}【单价】-{优惠金额}【优惠金额】-{代金券抵扣}【代金券抵扣】  说明： 实付金额计算公式得到的金额值等于amount - coupon_amount的差值。按账期类型查询时不返回计算公式。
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
  fee_records.[N].consume_time
    string    |参数名称：消费时间| |参数约束及描述：消费时间，UTC时间，格式：yyyy-MM-ddTHH:mm:ssZ。包周期、预留实例预付为交易时间，按需、预留实例按时计费为话单生失效时间。 说明：当statistic_type=3时有效。|
  fee_records.[N].relative_order_id
    string    |参数名称：客户订单关联的订单ID| |参数约束及描述：客户订单关联的订单ID，包年/包月资源的使用记录该字段才有值，按需资源则为空。当order_id为组合交易订单时，该字段才有值，当查询为普通订单时，此字段返回为空。|
  fee_records.[N].account_name
    string    |参数名称：消费的客户登录名称。| |参数约束及描述：范围限制：0-128，如果是普通客户或者企业子客户查询消费记录，只能查询到客户自己的消费记录，且此处显示的是客户自己的客户登录名称。 如果是企业主查询消费记录，可以查询到企业主以及企业子客户的消费记录，此处为消费的实际客户登录名称。如果是企业主自己的消费记录，则为企业主的客户登录名称；如果是某个企业子客户的消费记录，则此处为企业子的客户登录名称。|
  fee_records.[N].period_num
    number    |参数名称：周期数量| |参数的约束及描述：该参数非必填|
  total_count
    integer    结果集数量，只有成功才返回这个参数。
  currency
    string    货币单位代码： CNY：人民币
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "currency": "CNY",
  "fee_records": [
    {
      "adjustment_amount": 2.58,
      "amount": 34.96,
      "bill_date": "2020-12-06",
      "bill_type": 1,
      "bonus_amount": 2.4,
      "cash_amount": 1.23,
      "charge_mode": "1",
      "cloud_service_type": "hws.service.type.vpc",
      "consume_time": "2024-11-06T16:00:00Z",
      "coupon_amount": 0.33,
      "credit_amount": 1.24,
      "customer_id": "52190d93cb844a249c70fd1e1d416f8b",
      "debt_amount": -4.87,
      "discount_amount": 0.002,
      "effective_time": "2020-12-06T11:06:55Z",
      "enterprise_project_id": "0",
      "enterprise_project_name": "default",
      "expire_time": "2020-12-07T11:06:55Z",
      "flexipurchase_coupon_amount": 22.5,
      "formula": "（2月）【周期数】/（1）【周期转换】*（5997.5641元/月）【单价】-0.00【优惠金额】-0.00【代金券抵扣】",
      "free_resource_measure_id": 1,
      "free_resource_usage": 123,
      "id": "037e8a2b-bde9-4820-9801-5f9eb5153cba_1",
      "measure_id": 1,
      "official_amount": 34.96,
      "order_id": "CS21100100328BXN3",
      "period_type": "20",
      "product_id": "90301-686010-0--0",
      "product_name": "全动态BGP弹性IP_包月_北京一 北京四",
      "product_spec_desc": "动态BGP弹性IP",
      "region": "cn-north-1",
      "region_name": "CN North-Beijing1",
      "relative_order_id": "ECS20200PU70955",
      "resource_id": "4251f987c09c4d97a6b4784e4661f8ce",
      "resource_name": "hws.service.type.vpcname",
      "resource_tag": "resourceTag",
      "resource_type": "hws.resource.type.pm",
      "ri_usage": 30,
      "ri_usage_measure_id": 0,
      "sku_code": "5_bgp",
      "spec_size": 40,
      "spec_size_measure_id": 0,
      "stored_card_amount": 12.13,
      "sub_resource_id": null,
      "sub_resource_name": null,
      "sub_resource_type_code": null,
      "sub_resource_type_name": null,
      "sub_service_type_code": null,
      "sub_service_type_name": null,
      "trade_id": "BC0883684711",
      "trade_time": "2020-12-06T11:07:00Z",
      "unit": "元/1个(次)",
      "unit_price": 0,
      "usage": 101,
      "usage_measure_id": 1,
      "usage_type": "sdjhgkf"
    },
    {
      "adjustment_amount": 3.69,
      "amount": 0.81,
      "bill_date": "2020-12-05",
      "bill_type": 1,
      "bonus_amount": 4.63,
      "cash_amount": 2.25,
      "charge_mode": "1",
      "cloud_service_type": "hws.service.type.vpc",
      "consume_time": "2024-11-06T16:00:00Z",
      "coupon_amount": 0.07,
      "credit_amount": 1.23,
      "customer_id": "52190d93cb844a249c70fd1e1d416f8b",
      "debt_amount": -8.11,
      "discount_amount": 0.01,
      "effective_time": "2020-12-05T11:06:55Z",
      "enterprise_project_id": "0",
      "enterprise_project_name": "default",
      "expire_time": "2020-12-06T11:06:55Z",
      "flexipurchase_coupon_amount": 0.4,
      "formula": "（2月）【周期数】/（1）【周期转换】*（5997.5641元/月）【单价】-0.00【优惠金额】-0.00【代金券抵扣】",
      "free_resource_measure_id": 1,
      "free_resource_usage": 258,
      "id": "037e8a2b-bde******9eb5153cba_1",
      "measure_id": 1,
      "official_amount": 0.81,
      "order_id": "BC0883684711",
      "period_type": "20",
      "product_id": "00301-110660-0--0",
      "product_name": "调试15_4核8G_linux 包年",
      "product_spec_desc": "调试15_4核8G_linux",
      "region": "cn-north-1",
      "region_name": "CN North-Beijing1",
      "relative_order_id": null,
      "resource_id": "4251f987c09c4d97a6b4784e4661f8ce",
      "resource_name": "hws.service.type.vpcname",
      "resource_tag": "resourceTag",
      "resource_type": "hws.resource.type.ip",
      "ri_usage": 30,
      "ri_usage_measure_id": 0,
      "sku_code": "comtest15.linux",
      "spec_size": 40,
      "spec_size_measure_id": 0,
      "stored_card_amount": 0.34,
      "sub_resource_id": null,
      "sub_resource_name": null,
      "sub_resource_type_code": null,
      "sub_resource_type_name": null,
      "sub_service_type_code": null,
      "sub_service_type_name": null,
      "trade_id": "BC0883684711",
      "trade_time": "2020-12-05T11:07:00Z",
      "unit": "元/1个(次)",
      "unit_price": 0,
      "usage": 147,
      "usage_measure_id": 1,
      "usage_type": "dsfhjgbk"
    }
  ],
  "total_count": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

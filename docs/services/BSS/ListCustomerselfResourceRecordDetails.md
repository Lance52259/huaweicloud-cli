# ListCustomerselfResourceRecordDetails

客户在自建平台查询自己的资源详单，用于反映各类资源的消耗情况。

客户登录费用中心查询资源详单请参见[这里](https://support.huaweicloud.com/usermanual-billing/bills_topic_100000063.html)。

>![](public_sys-resources/icon-note.gif) **说明：** 
>由于资源消费呈现的是资源维度的8位小数原始消费金额，实际从账户扣费时按2位小数进行扣费（即扣到分），会存在精度差异，所以，不推荐消费汇总和资源消费直接对账。

- 云服务：BSS（BSS）
- 接口版本：v2
- 请求方式：`POST /v2/bills/customer-bills/res-records/query`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Language
    optional    string    header    大陆站默认中文，枚举：zh_cn：中文 en_us：英文
  --cycle
    required    string    body    查询的资源详单所在账期，东八区时间，格式为YYYY-MM。 示例：2019-01。  说明： 不支持2019年1月份之前的资源详单。
  --bill_cycle_begin
    optional    string    body    账期开始时间。格式为YYYY-MM-DD。 仅当query_type=DAILY时，必须传递账期开始时间。该参数不携带或携带值为null或携带为空串时，不作为筛选条件。
  --bill_cycle_end
    optional    string    body    账期结束时间。格式为YYYY-MM-DD。 仅当query_type=DAILY时，必须传递账期结束时间。该参数不携带或携带值为null或携带为空串时，不作为筛选条件。
  --bill_type
    optional    integer    body    账单类型。1：消费-新购 2：消费-续订 3：消费-变更 4：退款-退订 5：消费-使用 8：消费-自动续订 9：调账-补偿 14：消费-服务支持计划月末扣费 16：调账-扣费 18：消费-按月付费 20：退款-变更 23：消费-节省计划抵扣 24：退款-包年/包月转按需 25：消费-抹零补扣 103：消费-按年付费 此参数不携带或者携带值为null时，返回所有账单类型的资源详单数据记录。
  --charge_mode
    optional    integer    body    计费模式。 1 : 包年/包月3：按需10：预留实例11：节省计划 此参数不携带或者携带值为null时，返回所有计费模式的资源详单数据记录。
  --cloud_service_type
    optional    string    body    云服务类型编码，例如OBS的云服务类型编码为“hws.service.type.obs”。您可以调用查询云服务类型列表接口获取。 此参数不携带或携带值为空串或携带值为null时，不作为筛选条件。
  --enterprise_project_id
    optional    string    body    企业项目标识（企业项目ID）。 default项目对应ID：0未归集（表示该云服务不支持企业项目管理能力）项目对应ID：null其余项目对应ID获取方法请参见[如何获取企业项目ID](https://support.huaweicloud.com/usermanual-em/zh-cn_topic_0126101490.html)。此参数不携带或携带值为空串或携带值为null时，不作为筛选条件。
  --include_zero_record
    optional    boolean    body    返回是否包含应付金额为0的记录。 true: 包含false: 不包含 此参数不携带或携带值为空串或携带值为null时，不作为筛选条件。
  --limit
    optional    integer    body    页面大小。默认值为10。
  --method
    optional    string    body    查询方式。 oneself：客户自己sub_customer：企业子客户all：客户自己和企业子客户 此参数不携带或携带值为空串或携带值为null时，默认值为“all”，如果没有企业子客户，all的时候也是查询客户自己的数据。  说明： 若需要查询财务独立企业子的账单信息，前提是子账号已经接受了企业主账号的“允许查看子账号消费信息”的申请。申请方法见“变更子账号权限”。
  --offset
    optional    integer    body    偏移量，从0开始。默认值为0。  说明： offset用于分页处理，如不涉及分页，请使用默认值0。offset表示相对于满足条件的第一个数据的偏移量。如offset = 1，则返回满足条件的第二个数据至最后一个数据。 例如，满足查询条件的结果共10条数据，limit取值为10，offset取值为1，则返回的数据为2~10，第一条数据不返回。
  --payer_account_id
    optional    string    body    |参数名称：支付账号ID。| |参数的约束及描述：普通客户、财务独立企业子客户查询消费记录，只能查询到客户自己的消费记录，该参数不携带或携带为自身ID时，查询的都只是自身的消费记录； 企业主客户查询消费记录，不携带时，查询的是自身的、财务托管企业子、财务独立企业子的消费记录；入参自身ID时，查询的是自身的、财务托管企业子的消费记录；也可入参其名下财务独立企业子的客户ID，只查询该财务独立企业子的消费记录； 财务托管企业子查询消费记录，入参自身ID时，查询的是未与企业主关联时的消费记录；入参企业主客户ID时，查询的是与企业主关联后的消费记录；不携带时查询以上全部消费记录|
  --query_type
    optional    string    body    查询类型。默认值为BILLCYCLE。 BILLCYCLE：按月DAILY：按天仅当statistic_type=2或3时，支持传递query_type=DAILY。该参数不携带或携带值为null或携带为空串时，取默认值BILLCYCLE。
  --region
    optional    string    body    云服务区编码，例如：“cn-north-1”。具体请参见地区和终端节点对应云服务的“区域”列的值。 此参数不携带或携带值为空串或携带值为null时，不作为筛选条件。
  --res_instance_id
    optional    string    body    资源实例ID。 此参数不携带或携带值为空串或携带值为null时，不作为筛选条件。
  --resource_type
    optional    string    body    资源类型编码，例如ECS的VM为“hws.resource.type.vm”。您可以调用查询资源类型列表接口获取。 此参数不携带或携带值为空串或携带值为null时，不作为筛选条件。
  --statistic_type
    optional    integer    body    统计类型。默认值为1。 1：按账期2：按天3：按明细
  --sub_customer_id
    optional    string    body    企业子账号ID。  说明： 如果method取值不为sub_customer，则该参数无效。如果method取值为sub_customer，则该参数不能为空。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud BSS ListCustomerselfResourceRecordDetails --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BSS ListCustomerselfResourceRecordDetails --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "bill_cycle_begin": "2023-08-10T00:00:00Z",
    "bill_cycle_end": "2023-08-10T00:00:00Z",
    "bill_type": 1,
    "charge_mode": 1,
    "cloud_service_type": "hws.service.type.obs",
    "cycle": "2018-12",
    "enterprise_project_id": "6fbcf2f3-3164-4d32-9a3e-a8886dc38c24",
    "include_zero_record": "true",
    "limit": 10,
    "method": "string",
    "offset": 0,
    "payer_account_id": "string",
    "query_type": "BILLCYCLE",
    "region": "cn-north-1",
    "res_instance_id": "76cac05dba2a4e92967f2eb85c3bea7f",
    "resource_type": "hws.resource.type.vm",
    "statistic_type": 1,
    "sub_customer_id": "string"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud BSS ListCustomerselfResourceRecordDetails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  monthly_records.[N].cycle
    string    资源详单数据所在账期，东八区时间，格式为YYYY-MM。 例如2020-01。
  monthly_records.[N].bill_date
    string    消费日期，东八区时间，格式为YYYY-MM-DD。  说明： 当statistic_type=2时该字段才有值，否则返回null。
  monthly_records.[N].bill_type
    integer    账单类型。1：消费-新购 2：消费-续订 3：消费-变更 4：退款-退订 5：消费-使用 8：消费-自动续订 9：调账-补偿 14：消费-服务支持计划月末扣费 16：调账-扣费 18：消费-按月付费 20：退款-变更 23：消费-节省计划抵扣 24：退款-包年/包月转按需 25：消费-抹零补扣 103：消费-按年付费
  monthly_records.[N].customer_id
    string    消费的客户账号ID。 如果是普通客户或者企业子客户查询消费记录，只能查询到客户自己的消费记录，且此处显示的是客户自己的客户ID。如果是企业主查询消费记录，可以查询到企业主以及企业子客户的消费记录，此处为消费的实际客户ID。如果是企业主自己的消费记录，则为企业主ID；如果是某个企业子客户的消费记录，则此处为企业子账号ID。
  monthly_records.[N].region
    string    云服务区编码，例如：“cn-north-1”。具体请参见地区和终端节点对应云服务的“区域”列的值。
  monthly_records.[N].region_name
    string    云服务区名称，例如：“华北-北京一”。具体请参见地区和终端节点对应云服务的“区域名称”列的值。
  monthly_records.[N].cloud_service_type
    string    云服务类型编码，例如OBS的云服务类型编码为“hws.service.type.obs”。您可以调用查询云服务类型列表接口获取。
  monthly_records.[N].resource_Type_code
    string    资源类型编码，例如ECS的VM为“hws.resource.type.vm”。您可以调用查询资源类型列表接口获取。
  monthly_records.[N].cloud_service_type_name
    string    云服务类型名称。例如ECS的云服务类型名称为“弹性云服务器”。
  monthly_records.[N].resource_type_name
    string    资源类型名称。例如ECS的资源类型名称为“云主机”。
  monthly_records.[N].res_instance_id
    string    资源实例ID。
  monthly_records.[N].resource_name
    string    资源名称。客户在创建资源的时候，可以输入资源名称，有些资源也可以在管理资源时，修改资源名称。
  monthly_records.[N].resource_tag
    string    资源标签。客户在管理资源的时候，可以设置资源标签。
  monthly_records.[N].sku_code
    string    SKU编码，在账单中唯一标识一个资源的规格。
  monthly_records.[N].enterprise_project_id
    string    企业项目标识（企业项目ID）。 default项目对应ID：0未归集（表示该云服务不支持企业项目管理能力）项目对应ID：null其余项目对应ID获取方法请参见[如何获取企业项目ID](https://support.huaweicloud.com/usermanual-em/zh-cn_topic_0126101490.html)。
  monthly_records.[N].enterprise_project_name
    string    企业项目名称。
  monthly_records.[N].charge_mode
    integer    计费模式。 1 : 包年/包月3：按需10：预留实例11：节省计划
  monthly_records.[N].consume_amount
    number    客户购买云服务类型的消费金额，包含代金券、现金券，精确到小数点后2位。  说明： consume_amount的值等于cash_amount，credit_amount，coupon_amount，flexipurchase_coupon_amount，stored_card_amount，bonus_amount，debt_amount，adjustment_amount的总和。
  monthly_records.[N].cash_amount
    number    现金支付金额。
  monthly_records.[N].credit_amount
    number    信用额度支付金额。
  monthly_records.[N].coupon_amount
    number    代金券支付金额。
  monthly_records.[N].flexipurchase_coupon_amount
    number    现金券支付金额。
  monthly_records.[N].stored_card_amount
    number    储值卡支付金额。
  monthly_records.[N].bonus_amount
    number    奖励金支付金额（用于现网客户未使用完的奖励金）。
  monthly_records.[N].debt_amount
    number    欠费金额。
  monthly_records.[N].adjustment_amount
    number    欠费核销金额。
  monthly_records.[N].official_amount
    number    官网价。
  monthly_records.[N].discount_amount
    number    对应官网价折扣金额。
  monthly_records.[N].measure_id
    integer    金额单位。 1：元
  monthly_records.[N].period_type
    integer    周期类型： 19：年20：月24：天25：小时5：一次性
  monthly_records.[N].root_resource_id
    string    根资源标识。
  monthly_records.[N].parent_resource_id
    string    父资源标识。
  monthly_records.[N].trade_id
    string    订单ID 或 交易ID。 账单类型为1，2，3，4，8时为订单ID；其它场景下为： 交易ID(非月末扣费：应收ID；月末扣费：账单ID)。
  monthly_records.[N].id
    string    唯一标识。 该字段为预留字段。
  monthly_records.[N].product_spec_desc
    string    产品的规格描述。
  monthly_records.[N].sub_service_type_code
    string    整机的子云服务的自身的云服务类型编码。
  monthly_records.[N].sub_service_type_name
    string    整机的子云服务的自身的云服务类型名称。
  monthly_records.[N].sub_resource_type_code
    string    整机的子云服务的自身的资源类型编码。
  monthly_records.[N].sub_resource_type_name
    string    整机的子云服务的自身的资源类型名称。
  monthly_records.[N].sub_resource_id
    string    整机的子云服务的自身的资源ID，资源标识。（如果为预留实例，则为预留实例标识）
  monthly_records.[N].sub_resource_name
    string    整机的子云服务的自身的资源名称，资源标识。（如果为预留实例，则为预留实例标识）
  monthly_records.[N].pre_order_id
    string    原订单ID 。
  monthly_records.[N].az_code_infos.[N].az_code
    string    可用区编码。
  monthly_records.[N].payer_account_id
    string    |参数名称：支付账号ID。| |参数的约束及描述：如果是普通客户或者财务独立企业子客户或者企业主客户查询消费记录，此处为客户自己的客户ID。如果是财务托管企业子查询消费记录，此处为企业主客户ID或自己的客户ID。|
  monthly_records.[N].effective_time
    string    |参数名称：费用对应的资源使用的开始时间| |参数的约束及描述：费用对应的资源使用的开始时间，statistic_type=3有效，statistic_type=1或者2该字段保留。|
  monthly_records.[N].expire_time
    string    |参数名称：费用对应的资源使用的结束时间| |参数的约束及描述：费用对应的资源使用的结束时间，statistic_type=3有效，statistic_type=1或者2该字段保留。|
  monthly_records.[N].consume_time
    string    |参数名称：消费时间| |参数约束及描述：消费时间，UTC时间，格式：yyyy-MM-ddTHH:mm:ssZ。包周期、预留实例预付为交易时间，按需、预留实例按时计费为话单生失效时间。 说明：当statistic_type=3时有效。|
  monthly_records.[N].be_id
    string    |参数名称：华为云运营实体ID。| |参数约束及描述：华为云运营实体ID。|
  monthly_records.[N].extend_params.self_resource_id
    string    |参数名称：当前费用对应的资源ID| |参数约束及描述：当前费用对应的资源ID|
  monthly_records.[N].extend_params.relation_infos.[N].relative_resource_id
    string    |参数名称：关联资源ID。| |参数约束及描述：关联资源ID。|
  monthly_records.[N].extend_params.relation_infos.[N].relative_type
    string    |参数名称：关联资源类型。| |参数约束及描述：关联资源类型，父资源：PARENT；根资源：ROOT|
  monthly_records.[N].account_name
    string    |参数名称：消费的客户登录名称。| |参数约束及描述：范围限制：0-128，如果是普通客户或者企业子客户查询消费记录，只能查询到客户自己的消费记录，且此处显示的是客户自己的客户登录名称。 如果是企业主查询消费记录，可以查询到企业主以及企业子客户的消费记录，此处为消费的实际客户登录名称。如果是企业主自己的消费记录，则为企业主的客户登录名称；如果是某个企业子客户的消费记录，则此处为企业子的客户登录名称。|
  monthly_records.[N].period_num
    number    |参数名称：周期数量| |参数的约束及描述：该参数非必填|
  monthly_records.[N].is_spot
    string    是否竞价实例。该参数非必填，Y：是；N：否；--：不涉及（例如：包周期和预留实例不涉及此特性展示为"--"）。 说明：statistic_type=3有效，statistic_type=1或者2该字段保留。
  monthly_records.[N].promotion_type
    string    优惠类型。该参数非必填，优惠类型。不含折扣返回null或空串，多种折扣，逗号拼接，举例：300,500。 说明：statistic_type=3有效，statistic_type=1或者2该字段保留。
  monthly_records.[N].payment_type
    string    付款方式。该参数非必填，付款方式，节省计划和预留实例有值；枚举值：ALL_UPFRONT：全预付；PARTIAL_UPFRONT：部分预付；NO_UPFRONT：零预付。 说明：statistic_type=3有效，statistic_type=1或者2该字段保留。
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
  "monthly_records": [
    {
      "account_name": "be******7",
      "adjustment_amount": null,
      "az_code_infos": [
        {
          "az_code": "cn-north-1c"
        }
      ],
      "be_id": 0,
      "bill_date": "2020-03-01T00:00:00Z",
      "bill_type": 8,
      "bonus_amount": 0,
      "cash_amount": 0,
      "charge_mode": 10,
      "cloud_service_type": "hws.service.type.ec2",
      "cloud_service_type_name": "云硬盘",
      "consume_amount": 4.46,
      "consume_time": "2024-11-06T16:00:00Z",
      "coupon_amount": 0,
      "credit_amount": 0,
      "customer_id": "8caf348df5fa4529aba5aea760608845",
      "cycle": "2020-03",
      "debt_amount": 4.46,
      "discount_amount": 0,
      "effective_time": "2024-07-06T16:00:00Z",
      "enterprise_project_id": "-1",
      "enterprise_project_name": "未归集",
      "expire_time": "2024-07-07T16:00:00Z",
      "extend_params": {
        "relation_infos": [
          {
            "relative_resource_id": "BO******1234",
            "relative_type": "ROOT"
          }
        ],
        "self_resource_id": "BO******1234"
      },
      "flexipurchase_coupon_amount": 0,
      "id": "037e8a2b******01-5f9eb5153cba_1",
      "is_spot": "N",
      "measure_id": 1,
      "official_amount": 4.46,
      "parent_resource_id": null,
      "payer_account_id": "053a******89b88480",
      "payment_type": "ALL_UPFRONT",
      "period_num": 2,
      "period_type": 20,
      "pre_order_id": "CS23******54B1AEW4J",
      "product_spec_desc": "普通IO|200GB",
      "promotion_type": "300,500",
      "region": "cn-north-1",
      "region_name": "华北-北京一",
      "res_instance_id": "01154-73310087-0",
      "resource_Type_code": "hws.resource.type.vm",
      "resource_name": "hws.resource.type.volumename",
      "resource_tag": null,
      "resource_type_name": "云硬盘",
      "root_resource_id": null,
      "sku_code": "5_sbgp",
      "stored_card_amount": 0,
      "sub_resource_id": null,
      "sub_resource_name": null,
      "sub_resource_type_code": null,
      "sub_resource_type_name": null,
      "sub_service_type_code": null,
      "sub_service_type_name": null,
      "trade_id": "CSYD******214V3CC02"
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

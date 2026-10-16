# ShowCustomerOrderDetails

客户可以在伙伴销售平台查看订单详情。

客户登录费用中心查看订单详情请单击[这里](https://support.huaweicloud.com/usermanual-billing/order_topic_9000001.html)。

>![](public_sys-resources/icon-note.gif) **说明：** 
>如果想查询某条订单下的资源信息，请调用“[查询客户包年/包月资源列表](https://support.huaweicloud.com/api-oce/api_order_00021.html)”接口在请求参数输入订单号进行查询。

- 云服务：BSS（BSS）
- 接口版本：v2
- 请求方式：`GET /v2/orders/customer-orders/details/{{order_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言：中文：zh_CN 英文：en_US 缺省为zh_CN
  --order_id
    required    string    path    订单ID。
  --indirect_partner_id
    optional    string    query    云经销商ID。获取方法请参见[查询云经销商列表](https://support.huaweicloud.com/api-bpconsole/espp_00003.html)。华为云总经销商（一级经销商）查询云经销商的客户订单详情时，需要携带该参数；除此之外，此参数不做处理。否则只能查询自己客户的订单详情。
  --limit
    optional    integer    query    每页大小。默认值为10。此参数不携带或携带值为空或携带值为null，取默认值10。
  --offset
    optional    integer    query    偏移量，从0开始。默认值为0。此参数不携带或携带值为空或携带值为null，取默认值0。 说明： offset用于分页处理，如不涉及分页，请使用默认值0。offset表示相对于满足条件的第一个数据的偏移量。如offset = 1，则返回满足条件的第二个数据至最后一个数据。例如，满足查询条件的结果共10条数据，limit取值为10，offset取值为1，则返回的数据为2~10，第一条数据不返回。
```

## 请求示例

1. 执行 `hcloud BSS ShowCustomerOrderDetails --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BSS ShowCustomerOrderDetails --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "order_id": "value"
  },
  "query": {
    "indirect_partner_id": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud BSS ShowCustomerOrderDetails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    订单项个数。
  order_info.order_id
    string    订单ID。
  order_info.customer_id
    string    客户账号ID。
  order_info.service_type_code
    string    云服务类型编码，例如OBS的云服务类型编码为“hws.service.type.obs”。您可以调用查询云服务类型列表接口获取。
  order_info.service_type_name
    string    云服务类型名称。例如ECS的云服务类型名称为“弹性云服务器”。
  order_info.source_type
    integer    客户订单来源类型。1：客户 2：代理 3：合同 4：分销商 5：页面删除资源 6：补录订单 7：补偿订单 8：系统自动创建
  order_info.status
    integer    订单状态。 1：待审核2：待退款3：处理中4：已取消5：已完成6：待付款9：待确认10：待发货11：待收货12：待上门取货13：换新中
  order_info.order_type
    integer    订单类型。 1：开通2：续订3：变更4：退订10：包年/包月转按需11：按需转包年/包月13：试用14：转商用15：费用调整
  order_info.amount_after_discount
    number    订单优惠后金额（实付价格，不含券不含卡）。
  order_info.official_amount
    number    订单金额（官网价）。 退订订单中，该金额等于currencyAfterDiscount。
  order_info.measure_id
    integer    订单金额度量单位。 1：元
  order_info.create_time
    string    创建时间 。 UTC时间，格式：yyyy-MM-dd'T'HH:mm:ss'Z'，如“2019-05-06T08:05:01Z”。 其中，HH范围是0～23，mm和ss范围是0～59。
  order_info.payment_time
    string    支付时间。 UTC时间，格式：yyyy-MM-dd'T'HH:mm:ss'Z'，如“2019-05-06T08:05:01Z”。 其中，HH范围是0～23，mm和ss范围是0～59。
  order_info.currency
    string    货币编码。
  order_info.contract_id
    string    合同ID。
  order_info.amount_info.discounts.[N].discount_type
    string    折扣类型： 200：促销产品折扣300：促销折扣券301：促销代金券302：促销现金券500：代理订购指定折扣501：代理订购指定减免502：代理订购指定一口价600：折扣返利合同601：渠道框架合同602：专款专用合同603：线下直签合同604：电销授权合同605：商务合同折扣606：渠道商务合同折扣607：合作伙伴授权折扣609：订单调价折扣610：免单金额700：促销折扣800：充值帐户折扣900：产品本身折扣901：基准价一口价的折扣
  order_info.amount_info.discounts.[N].discount_amount
    number    折扣金额。
  order_info.amount_info.flexipurchase_coupon_amount
    number    现金券金额。
  order_info.amount_info.coupon_amount
    number    代金券金额。
  order_info.amount_info.stored_card_amount
    number    储值卡金额。
  order_info.amount_info.commission_amount
    number    手续费（仅退订订单存在）。
  order_info.amount_info.consumed_amount
    number    消费金额（仅退订订单存在）。
  order_info.user_name
    string    订单创建者名称。 如果是客户自己下单，则此处返回下单操作员的登录名称；如果是运营人员从后台下单，则此处返回“运营人员”；如果是运营系统自动触发下单，则此处返回“运营系统”。
  order_info.pending_payment_end_time
    string    订单待付款截止时间。UTC时间，格式：yyyy-MM-ddTHH:mm:ssZ，如“2019-05-06T08:05:01Z”。其中，HH范围是0～23，mm和ss范围是0～59。
  order_info.sub_order_infos.[N].order_id
    string    订单ID。
  order_info.sub_order_infos.[N].customer_id
    string    客户账号ID。
  order_info.sub_order_infos.[N].service_type_code
    string    云服务类型编码，例如OBS的云服务类型编码为“hws.service.type.obs”。您可以调用查询云服务类型列表接口获取。
  order_info.sub_order_infos.[N].service_type_name
    string    云服务类型名称。例如ECS的云服务类型名称为“弹性云服务器”。
  order_info.sub_order_infos.[N].source_type
    integer    客户订单来源类型。1：客户 2：代理 3：合同 4：分销商 5：页面删除资源 6：补录订单 7：补偿订单 8：系统自动创建
  order_info.sub_order_infos.[N].status
    integer    订单状态。 1：待审核2：待退款3：处理中4：已取消5：已完成6：待付款9：待确认10：待发货11：待收货12：待上门取货13：换新中
  order_info.sub_order_infos.[N].order_type
    integer    订单类型。 1：开通2：续订3：变更4：退订10：包年/包月转按需11：按需转包年/包月13：试用14：转商用15：费用调整
  order_info.sub_order_infos.[N].amount_after_discount
    number    订单优惠后金额（实付价格，不含券不含卡）。
  order_info.sub_order_infos.[N].official_amount
    number    订单金额（官网价）。 退订订单中，该金额等于currencyAfterDiscount。
  order_info.sub_order_infos.[N].measure_id
    integer    订单金额度量单位。 1：元
  order_info.sub_order_infos.[N].create_time
    string    创建时间 。 UTC时间，格式：yyyy-MM-dd'T'HH:mm:ss'Z'，如“2019-05-06T08:05:01Z”。 其中，HH范围是0～23，mm和ss范围是0～59。
  order_info.sub_order_infos.[N].payment_time
    string    支付时间。 UTC时间，格式：yyyy-MM-dd'T'HH:mm:ss'Z'，如“2019-05-06T08:05:01Z”。 其中，HH范围是0～23，mm和ss范围是0～59。
  order_info.sub_order_infos.[N].currency
    string    货币编码。
  order_info.sub_order_infos.[N].contract_id
    string    合同ID。
  order_info.sub_order_infos.[N].amount_info.discounts.[N].discount_type
    string    折扣类型： 200：促销产品折扣300：促销折扣券301：促销代金券302：促销现金券500：代理订购指定折扣501：代理订购指定减免502：代理订购指定一口价600：折扣返利合同601：渠道框架合同602：专款专用合同603：线下直签合同604：电销授权合同605：商务合同折扣606：渠道商务合同折扣607：合作伙伴授权折扣609：订单调价折扣610：免单金额700：促销折扣800：充值帐户折扣900：产品本身折扣901：基准价一口价的折扣
  order_info.sub_order_infos.[N].amount_info.discounts.[N].discount_amount
    number    折扣金额。
  order_info.sub_order_infos.[N].amount_info.flexipurchase_coupon_amount
    number    现金券金额。
  order_info.sub_order_infos.[N].amount_info.coupon_amount
    number    代金券金额。
  order_info.sub_order_infos.[N].amount_info.stored_card_amount
    number    储值卡金额。
  order_info.sub_order_infos.[N].amount_info.commission_amount
    number    手续费（仅退订订单存在）。
  order_info.sub_order_infos.[N].amount_info.consumed_amount
    number    消费金额（仅退订订单存在）。
  order_info.sub_order_infos.[N].user_name
    string    订单创建者名称。 如果是客户自己下单，则此处返回下单操作员的登录名称；如果是运营人员从后台下单，则此处返回“运营人员”；如果是运营系统自动触发下单，则此处返回“运营系统”。
  order_info.sub_order_infos.[N].pending_payment_end_time
    string    订单待付款截止时间。UTC时间，格式：yyyy-MM-ddTHH:mm:ssZ，如“2019-05-06T08:05:01Z”。其中，HH范围是0～23，mm和ss范围是0～59。
  order_line_items.[N].order_line_item_id
    string    订单项ID。
  order_line_items.[N].service_type_code
    string    云服务类型编码，例如OBS的云服务类型编码为“hws.service.type.obs”。您可以调用查询云服务类型列表接口获取。
  order_line_items.[N].service_type_name
    string    云服务类型名称。例如ECS的云服务类型名称为“弹性云服务器”。
  order_line_items.[N].product_id
    string    产品ID。
  order_line_items.[N].product_spec_desc
    string    产品规格描述。
  order_line_items.[N].period_type
    integer    周期类型。 0：天1：周2：月3：年4：小时5：一次性6：按需（预留）7：按用量报表使用（预留）
  order_line_items.[N].period_num
    integer    周期数量。  说明： 当订单为退订资源的订单时，参数取值为null。
  order_line_items.[N].effective_time
    string    生效时间。 UTC时间，格式：yyyy-MM-dd'T'HH:mm:ss'Z'，如“2019-05-06T08:05:01Z”。 其中，HH范围是0～23，mm和ss范围是0～59。
  order_line_items.[N].expire_time
    string    失效时间。 UTC时间，格式：yyyy-MM-dd'T'HH:mm:ss'Z'，如“2019-05-06T08:05:01Z”。 其中，HH范围是0～23，mm和ss范围是0～59。
  order_line_items.[N].subscription_num
    integer    订购数量。
  order_line_items.[N].amount_after_discount
    number    订单优惠后金额（实付价格，不含券不含卡）。
  order_line_items.[N].official_amount
    number    订单金额（官网价）。 退订订单中，该金额等于currencyAfterDiscount。
  order_line_items.[N].amount_info.discounts.[N].discount_type
    string    折扣类型： 200：促销产品折扣300：促销折扣券301：促销代金券302：促销现金券500：代理订购指定折扣501：代理订购指定减免502：代理订购指定一口价600：折扣返利合同601：渠道框架合同602：专款专用合同603：线下直签合同604：电销授权合同605：商务合同折扣606：渠道商务合同折扣607：合作伙伴授权折扣609：订单调价折扣610：免单金额700：促销折扣800：充值帐户折扣900：产品本身折扣901：基准价一口价的折扣
  order_line_items.[N].amount_info.discounts.[N].discount_amount
    number    折扣金额。
  order_line_items.[N].amount_info.flexipurchase_coupon_amount
    number    现金券金额。
  order_line_items.[N].amount_info.coupon_amount
    number    代金券金额。
  order_line_items.[N].amount_info.stored_card_amount
    number    储值卡金额。
  order_line_items.[N].amount_info.commission_amount
    number    手续费（仅退订订单存在）。
  order_line_items.[N].amount_info.consumed_amount
    number    消费金额（仅退订订单存在）。
  order_line_items.[N].currency
    string    货币编码。
  order_line_items.[N].category_code
    string    产品目录编码。
  order_line_items.[N].product_owner_service
    string    产品归属的云服务类型编码。 云服务类型编码，例如OBS的云服务类型编码为“hws.service.type.obs”。您可以调用查询云服务类型列表接口获取。
  order_line_items.[N].commercial_resource
    string    商务归属的资源类型编码。 资源类型编码，例如ECS的VM为“hws.resource.type.vm”。您可以调用查询资源类型列表接口获取。
  order_line_items.[N].base_product_info.product_id
    string    产品ID。
  order_line_items.[N].base_product_info.product_spec_desc
    string    产品规格描述。
  order_line_items.[N].base_product_info.category_code
    string    产品目录编码。
  order_line_items.[N].base_product_info.product_owner_service
    string    产品归属的云服务类型编码。
  order_line_items.[N].base_product_info.commercial_resource
    string    商务归属的资源类型编码。
  order_line_items.[N].order_id
    string    订单ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "order_info": {
    "amount_after_discount": -277.92,
    "amount_info": {
      "commission_amount": 30.88,
      "consumed_amount": 0,
      "coupon_amount": null,
      "discounts": [],
      "flexipurchase_coupon_amount": null,
      "stored_card_amount": null
    },
    "contract_id": null,
    "create_time": "2018-12-21T19:21:03Z",
    "currency": "CNY",
    "customer_id": "982f05775ec94da390c3f174b058fb46",
    "measure_id": 1,
    "official_amount": -277.92,
    "order_id": "CS18122203217MRPB",
    "order_type": 4,
    "payment_time": null,
    "pending_payment_end_time": "2020-05-06T08:05:01Z",
    "service_type_code": "hws.service.type.obs",
    "source_type": 1,
    "status": 5,
    "sub_order_infos": [],
    "user_name": "h******55"
  },
  "order_line_items": [
    {
      "amount_after_discount": -33.12,
      "amount_info": {
        "commission_amount": 3.68,
        "consumed_amount": 0,
        "coupon_amount": null,
        "discounts": [],
        "flexipurchase_coupon_amount": null,
        "stored_card_amount": null
      },
      "base_product_info": null,
      "category_code": "hws.resource.storage1.evs",
      "commercial_resource": null,
      "currency": "CNY",
      "effective_time": "2018-12-21T19:21:03Z",
      "expire_time": "2019-12-22T15:59:59Z",
      "official_amount": -33.12,
      "order_id": "CS18122203217MRPB",
      "order_line_item_id": "CS18122203217MRPB-000001",
      "period_num": null,
      "period_type": 3,
      "product_id": "00301-01026-0--1",
      "product_owner_service": null,
      "product_spec_desc": "普通IO|40.0GB",
      "service_type_code": "hws.service.type.ebs",
      "subscription_num": 1
    },
    {
      "amount_after_discount": -244.8,
      "amount_info": {
        "commission_amount": 27.2,
        "consumed_amount": 0,
        "coupon_amount": null,
        "discounts": [],
        "flexipurchase_coupon_amount": null,
        "stored_card_amount": null
      },
      "base_product_info": {
        "category_code": "hws.resource.computing.ecs",
        "commercial_resource": null,
        "product_id": "00301-01026-0--1",
        "product_owner_service": null,
        "product_spec_desc": "普通IO|20.0GB"
      },
      "category_code": "hws.resource.computing.ecs",
      "commercial_resource": null,
      "currency": "CNY",
      "effective_time": "2018-12-21T19:21:03Z",
      "expire_time": "2019-12-22T15:59:59Z",
      "official_amount": -244.8,
      "order_id": "CS18122203217MRPB",
      "order_line_item_id": "CS18122203217MRPB-000002",
      "period_num": null,
      "period_type": 3,
      "product_id": "00301-02019-0--1",
      "product_owner_service": null,
      "product_spec_desc": "通用计算型|s2.medium.4|1vCPUs|4GB|linux",
      "service_type_code": "hws.service.type.obs",
      "subscription_num": 1
    }
  ],
  "total_count": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

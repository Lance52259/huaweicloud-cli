# ListCustomerOrders

客户购买包年/包月资源后，可以查看待审核、处理中、已取消、已完成和待支付等状态的订单。

伙伴登录伙伴中心查看客户订单请单击[这里](https://support.huaweicloud.com/usermanual-bpconsole/zh-cn_topic_0076200001.html)。

>![](public_sys-resources/icon-note.gif) **说明：** 
>如果想查询某条订单下的资源信息，在调用本接口获取订单ID后，请调用“[查询客户包年/包月资源列表](https://support.huaweicloud.com/api-oce/api_order_00021.html)”接口在请求参数输入订单号进行查询。

- 云服务：BSS（BSS）
- 接口版本：v2
- 请求方式：`GET /v2/orders/customer-orders`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --create_time_begin
    optional    string    query    订单创建开始时间。UTC时间，格式：yyyy-MM-dd'T'HH:mm:ss'Z'，如“2019-05-06T08:05:01Z”。其中，HH范围是0～23，mm和ss范围是0～59。订单创建开始时间与订单创建结束时间间隔不能超过1年。此参数不携带或携带值为空时，不作为筛选条件。
  --create_time_end
    optional    string    query    订单创建结束时间。UTC时间，格式：yyyy-MM-dd'T'HH:mm:ss'Z'，如“2019-05-06T08:05:01Z”。其中，HH范围是0～23，mm和ss范围是0～59。订单创建开始时间与订单创建结束时间间隔不能超过1年。此参数不携带或携带值为空时，不作为筛选条件。
  --customer_id
    optional    string    query    客户账号ID。您可以调用查询客户列表接口获取customer_id。此参数不携带或携带值为空时，不作为筛选条件。
  --indirect_partner_id
    optional    string    query    云经销商ID。获取方法请参见[查询云经销商列表](https://support.huaweicloud.com/api-bpconsole/espp_00003.html)。华为云总经销商（一级经销商）查询云经销商的客户订单列表时，需要携带该参数；否则只能查询自己客户的订单列表。
  --limit
    optional    integer    query    每次查询的订单数量，默认值为10。此参数不携带或携带值为空或携带值为null，取默认值10。
  --method
    optional    string    query    查询方式。oneself：客户自己订单sub_customer：客户给企业子代付订单此参数不携带或携带值为空串或携带值为null时，默认值为“oneself”。
  --offset
    optional    integer    query    偏移量，从0开始。默认值为0。此参数不携带或携带值为空或携带值为null，取默认值10。 说明： offset用于分页处理，如不涉及分页，请使用默认值0。offset表示相对于满足条件的第一个数据的偏移量。如offset = 1，则返回满足条件的第二个数据至最后一个数据。例如，满足查询条件的结果共10条数据，limit取值为10，offset取值为1，则返回的数据为2~10，第一条数据不返回。
  --order_by
    optional    string    query    查询的订单列表排序。大小写不敏感。支持按照创建时间进行排序，带-表示倒序。创建时间：升序为createTime，倒序为-createTime。此参数不携带或携带值为空时，不作为筛选条件。
  --order_id
    optional    string    query    订单ID。大小写不敏感。此参数不携带或携带值为空时，不作为筛选条件。 说明： 使用特殊字符进行查询的时候，请注意进行URL编码转换，如“%”的转码应为“%25”。
  --order_type
    optional    string    query    订单类型：1：开通2：续订3：变更4：退订10：包年/包月转按需11：按需转包年/包月13：试用14：转商用15：费用调整此参数不携带或携带值为空时，不作为筛选条件。
  --payment_time_begin
    optional    string    query    订单支付开始时间。UTC时间，格式：yyyy-MM-dd'T'HH:mm:ss'Z'，如“2019-05-06T08:05:01Z”。其中，HH范围是0～23，mm和ss范围是0～59。订单支付开始时间与订单支付结束时间间隔不能超过1年。此参数不携带或携带值为空时，不作为筛选条件。
  --payment_time_end
    optional    string    query    订单支付结束时间。UTC时间，格式：yyyy-MM-dd'T'HH:mm:ss'Z'，如“2019-05-06T08:05:01Z”。其中，HH范围是0～23，mm和ss范围是0～59。订单支付开始时间与订单支付结束时间间隔不能超过1年。此参数不携带或携带值为空时，不作为筛选条件。
  --service_type_code
    optional    string    query    云服务类型编码，例如OBS的云服务类型编码为“hws.service.type.obs”。大小写不敏感。您可以调用查询云服务类型列表接口获取。此参数不携带或携带值为空时，不作为筛选条件。
  --status
    optional    integer    query    订单状态：1：待审核3：处理中4：已取消5：已完成6：待支付9：待确认此参数不携带或携带值为空时，不作为筛选条件。
```

## 请求示例

1. 执行 `hcloud BSS ListCustomerOrders --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BSS ListCustomerOrders --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "create_time_begin": "value",
    "create_time_end": "value",
    "customer_id": "value",
    "indirect_partner_id": "value",
    "limit": 1,
    "method": "value",
    "offset": 1,
    "order_by": "value",
    "order_id": "value",
    "order_type": "value",
    "payment_time_begin": "value",
    "payment_time_end": "value",
    "service_type_code": "value",
    "status": 1
  }
}
```

```bash
hcloud BSS ListCustomerOrders --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    大于等于0的整数。 符合条件的记录总数。
  order_infos.[N].order_id
    string    订单ID。
  order_infos.[N].customer_id
    string    客户账号ID。
  order_infos.[N].service_type_code
    string    云服务类型编码，例如OBS的云服务类型编码为“hws.service.type.obs”。您可以调用查询云服务类型列表接口获取。
  order_infos.[N].service_type_name
    string    云服务类型名称。例如ECS的云服务类型名称为“弹性云服务器”。
  order_infos.[N].source_type
    integer    客户订单来源类型。1：客户 2：代理 3：合同 4：分销商 5：页面删除资源 6：补录订单 7：补偿订单 8：系统自动创建
  order_infos.[N].status
    integer    订单状态： 1：待审核2：待退款3：处理中4：已取消5：已完成6：待支付9：待确认10：待发货11：待收货12：待上门取货13：换新中
  order_infos.[N].order_type
    integer    订单类型： 1：开通2：续订3：变更4：退订11：按需转包年/包月13：试用14：转商用15：费用调整
  order_infos.[N].amount_after_discount
    number    订单优惠后金额（不含券不含卡的实付价格）。
  order_infos.[N].official_amount
    number    订单金额（官网价）。 退订订单中，该金额等于amount_after_discount。
  order_infos.[N].measure_id
    integer    订单金额度量单位： 1：元
  order_infos.[N].create_time
    string    创建时间 。 UTC时间，格式：yyyy-MM-dd'T'HH:mm:ss'Z'，如“2019-05-06T08:05:01Z”。 其中，HH范围是0～23，mm和ss范围是0～59。
  order_infos.[N].payment_time
    string    支付时间。 UTC时间，格式：yyyy-MM-dd'T'HH:mm:ss'Z'，如“2019-05-06T08:05:01Z”。 其中，HH范围是0～23，mm和ss范围是0～59。
  order_infos.[N].currency
    string    货币编码。
  order_infos.[N].contract_id
    string    合同ID。
  order_infos.[N].amount_info.discounts.[N].discount_type
    string    折扣类型： 200：促销产品折扣300：促销折扣券301：促销代金券302：促销现金券500：代理订购指定折扣501：代理订购指定减免502：代理订购指定一口价600：折扣返利合同601：渠道框架合同602：专款专用合同603：线下直签合同604：电销授权合同605：商务合同折扣606：渠道商务合同折扣607：合作伙伴授权折扣609：订单调价折扣610：免单金额700：促销折扣800：充值帐户折扣900：产品本身折扣901：基准价一口价的折扣
  order_infos.[N].amount_info.discounts.[N].discount_amount
    number    折扣金额。
  order_infos.[N].amount_info.flexipurchase_coupon_amount
    number    现金券金额。
  order_infos.[N].amount_info.coupon_amount
    number    代金券金额。
  order_infos.[N].amount_info.stored_card_amount
    number    储值卡金额。
  order_infos.[N].amount_info.commission_amount
    number    手续费（仅退订订单存在）。
  order_infos.[N].amount_info.consumed_amount
    number    消费金额（仅退订订单存在）。
  order_infos.[N].enterprise_projects.[N].id
    string    |参数名称：企业项目id| |参数约束及描述：最大长度256|
  order_infos.[N].enterprise_projects.[N].name
    string    |参数名称：企业项目名称| |参数约束及描述：最大长度256|
  order_infos.[N].sub_order_infos.[N].order_id
    string    订单ID。
  order_infos.[N].sub_order_infos.[N].customer_id
    string    客户账号ID。
  order_infos.[N].sub_order_infos.[N].service_type_code
    string    云服务类型编码，例如OBS的云服务类型编码为“hws.service.type.obs”。您可以调用查询云服务类型列表接口获取。
  order_infos.[N].sub_order_infos.[N].service_type_name
    string    云服务类型名称。例如ECS的云服务类型名称为“弹性云服务器”。
  order_infos.[N].sub_order_infos.[N].source_type
    integer    客户订单来源类型。1：客户 2：代理 3：合同 4：分销商 5：页面删除资源 6：补录订单 7：补偿订单 8：系统自动创建
  order_infos.[N].sub_order_infos.[N].status
    integer    订单状态： 1：待审核2：待退款3：处理中4：已取消5：已完成6：待支付9：待确认10：待发货11：待收货12：待上门取货13：换新中
  order_infos.[N].sub_order_infos.[N].order_type
    integer    订单类型： 1：开通2：续订3：变更4：退订11：按需转包年/包月13：试用14：转商用15：费用调整
  order_infos.[N].sub_order_infos.[N].amount_after_discount
    number    订单优惠后金额（不含券不含卡的实付价格）。
  order_infos.[N].sub_order_infos.[N].official_amount
    number    订单金额（官网价）。 退订订单中，该金额等于amount_after_discount。
  order_infos.[N].sub_order_infos.[N].measure_id
    integer    订单金额度量单位： 1：元
  order_infos.[N].sub_order_infos.[N].create_time
    string    创建时间 。 UTC时间，格式：yyyy-MM-dd'T'HH:mm:ss'Z'，如“2019-05-06T08:05:01Z”。 其中，HH范围是0～23，mm和ss范围是0～59。
  order_infos.[N].sub_order_infos.[N].payment_time
    string    支付时间。 UTC时间，格式：yyyy-MM-dd'T'HH:mm:ss'Z'，如“2019-05-06T08:05:01Z”。 其中，HH范围是0～23，mm和ss范围是0～59。
  order_infos.[N].sub_order_infos.[N].currency
    string    货币编码。
  order_infos.[N].sub_order_infos.[N].contract_id
    string    合同ID。
  order_infos.[N].sub_order_infos.[N].amount_info.discounts.[N].discount_type
    string    折扣类型： 200：促销产品折扣300：促销折扣券301：促销代金券302：促销现金券500：代理订购指定折扣501：代理订购指定减免502：代理订购指定一口价600：折扣返利合同601：渠道框架合同602：专款专用合同603：线下直签合同604：电销授权合同605：商务合同折扣606：渠道商务合同折扣607：合作伙伴授权折扣609：订单调价折扣610：免单金额700：促销折扣800：充值帐户折扣900：产品本身折扣901：基准价一口价的折扣
  order_infos.[N].sub_order_infos.[N].amount_info.discounts.[N].discount_amount
    number    折扣金额。
  order_infos.[N].sub_order_infos.[N].amount_info.flexipurchase_coupon_amount
    number    现金券金额。
  order_infos.[N].sub_order_infos.[N].amount_info.coupon_amount
    number    代金券金额。
  order_infos.[N].sub_order_infos.[N].amount_info.stored_card_amount
    number    储值卡金额。
  order_infos.[N].sub_order_infos.[N].amount_info.commission_amount
    number    手续费（仅退订订单存在）。
  order_infos.[N].sub_order_infos.[N].amount_info.consumed_amount
    number    消费金额（仅退订订单存在）。
  order_infos.[N].sub_order_infos.[N].enterprise_projects.[N].id
    string    |参数名称：企业项目id| |参数约束及描述：最大长度256|
  order_infos.[N].sub_order_infos.[N].enterprise_projects.[N].name
    string    |参数名称：企业项目名称| |参数约束及描述：最大长度256|
  order_infos.[N].agent_pay_info.paying_agent_id
    string    |参数名称：订单代理支付人的客户账号ID。| |参数的约束及描述：订单代理支付人的客户账号ID|
  order_infos.[N].agent_pay_info.is_agent_pay
    boolean    |参数名称：是否代理支付。| |参数的约束及描述：是否代理支付。true：代理支付，不为ture时为非代理支付订单|
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "order_infos": [
    {
      "agent_pay_info": {
        "is_agent_pay": true,
        "paying_agent_id": "17a80a*********c9618"
      },
      "amount_after_discount": 0,
      "amount_info": {
        "commission_amount": null,
        "consumed_amount": null,
        "coupon_amount": 0,
        "discounts": [
          {
            "discount_amount": 15,
            "discount_type": "700"
          },
          {
            "discount_amount": 85,
            "discount_type": "302"
          }
        ],
        "flexipurchase_coupon_amount": 85,
        "stored_card_amount": 0
      },
      "contract_id": null,
      "create_time": "2020-05-06T09:08:03Z",
      "currency": "CNY",
      "customer_id": "17a80a9f9d3949ddb60ee73a5b3c9618",
      "enterprise_projects": [
        {
          "id": "0",
          "name": "default"
        }
      ],
      "measure_id": 1,
      "official_amount": 100,
      "order_id": "CS1905251035OA1AF",
      "order_type": 1,
      "payment_time": "2020-05-06T09:08:03Z",
      "service_type_code": "hws.service.type.rds",
      "source_type": 1,
      "status": 5,
      "sub_order_infos": []
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

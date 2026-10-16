# ListIssuedPartnerCoupons

合作伙伴可以查询已发放的优惠券列表。

伙伴登录伙伴中心，进入“客户业务** **\> 代金券管理”，选择“已发放代金券”页签，即可查询已发放的代金券。

伙伴登录伙伴中心，进入“客户业务 \> 现金券管理”，选择“已发放现金券”页签，即可查询已发放的现金券。

>![](public_sys-resources/icon-note.gif) **说明：** 
>-   只可查到失效时间在12个月内的代金/现金劵。
>-   在API只可以查询代售子客户已发放的代金/现金劵，在伙伴中心可以查询代售和顾问销售已发放的代金/现金劵，对比一致性时需要注意关联模式是否一致。

- 云服务：BSS（BSS）
- 接口版本：v2
- 请求方式：`GET /v2/promotions/benefits/partner-coupons`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --coupon_id
    optional    string    query    优惠券ID。此参数不携带或携带值为空时，不作为筛选条件；携带值为null时，作为筛选条件；不支持携带值为空串。
  --coupon_type
    optional    integer    query    优惠券类型。1：代金券4：现金券此参数不携带或携带值为空或携带值为null时，不作为筛选条件。
  --create_time_begin
    optional    string    query    创建时间（开始）。UTC时间，格式：yyyy-MM-dd'T'HH:mm:ss'Z'，如“2019-05-06T08:05:01Z”。其中，HH范围是0～23，mm和ss范围是0～59。输入这个条件，会查询出创建时间大于这个时间的记录。此参数不携带或携带值为空时，不作为筛选条件。
  --create_time_end
    optional    string    query    创建时间（结束）。UTC时间，格式：yyyy-MM-dd'T'HH:mm:ss'Z'，如“2019-05-06T08:05:01Z”。其中，HH范围是0～23，mm和ss范围是0～59。输入这个条件，会查询出创建时间小于这个时间的记录。此参数不携带或携带值为空时，不作为筛选条件。
  --customer_id
    optional    string    query    客户账号ID。您可以调用[查询客户列表](https://support.huaweicloud.com/api-bpconsole/mc_00021.html)接口获取customer_id。此参数不携带或携带值为空时，不作为筛选条件；携带值为空串或携带值为null时，作为筛选条件。
  --effective_time_begin
    optional    string    query    生效时间（开始）。UTC时间，格式：yyyy-MM-dd'T'HH:mm:ss'Z'，如“2019-05-06T08:05:01Z”。其中，HH范围是0～23，mm和ss范围是0～59。输入这个条件，会查询出生效时间大于这个时间的记录。此参数不携带或携带值为空时，不作为筛选条件。
  --effective_time_end
    optional    string    query    生效时间（结束）。UTC时间，格式：yyyy-MM-dd'T'HH:mm:ss'Z'，如“2019-05-06T08:05:01Z”。其中，HH范围是0～23，mm和ss范围是0～59。输入这个条件，会查询出生效时间小于这个时间的记录。此参数不携带或携带值为空时，不作为筛选条件。
  --expire_time_begin
    optional    string    query    失效时间（开始）。UTC时间，格式：yyyy-MM-dd'T'HH:mm:ss'Z'，如“2019-05-06T08:05:01Z”。其中，HH范围是0～23，mm和ss范围是0～59。输入这个条件，会查询出失效时间大于这个时间的记录。此参数不携带或携带值为空时，不作为筛选条件。
  --expire_time_end
    optional    string    query    失效时间（结束）。UTC时间，格式：yyyy-MM-dd'T'HH:mm:ss'Z'，如“2019-05-06T08:05:01Z”。其中，HH范围是0～23，mm和ss范围是0～59。输入这个条件，会查询出失效时间小于这个时间的记录。此参数不携带或携带值为空时，不作为筛选条件。
  --indirect_partner_id
    optional    string    query    云经销商ID。获取方法请参见[查询云经销商列表](https://support.huaweicloud.com/api-bpconsole/espp_00003.html)。华为云总经销商（一级经销商）查询云经销商发放给子客户的优惠券时，需要携带该参数；否则只能查询发放给自己子客户的优惠券。
  --limit
    optional    integer    query    查询的每页数量。默认值为10。
  --offset
    optional    integer    query    偏移量，从0开始。默认值为0。 说明： offset用于分页处理，如不涉及分页，请使用默认值0。offset表示相对于满足条件的第一个数据的偏移量。如offset = 1，则返回满足条件的第二个数据至最后一个数据。例如，满足查询条件的结果共10条数据，limit取值为10，offset取值为1，则返回的数据为2~10，第一条数据不返回。
  --order_id
    optional    string    query    订单ID。此参数不携带或携带值为空时，不作为筛选条件；携带值为null时，作为筛选条件；不支持携带值为空串。
  --status
    optional    integer    query    客户优惠券实例状态：1：未激活2：可使用3：已使用4：已过期5：已回收此参数不携带或携带值为空或携带值为null时，不作为筛选条件。
```

## 请求示例

1. 执行 `hcloud BSS ListIssuedPartnerCoupons --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BSS ListIssuedPartnerCoupons --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "coupon_id": "value",
    "coupon_type": 1,
    "create_time_begin": "value",
    "create_time_end": "value",
    "customer_id": "value",
    "effective_time_begin": "value",
    "effective_time_end": "value",
    "expire_time_begin": "value",
    "expire_time_end": "value",
    "indirect_partner_id": "value",
    "limit": 1,
    "offset": 1,
    "order_id": "value",
    "status": 1
  }
}
```

```bash
hcloud BSS ListIssuedPartnerCoupons --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    总数。
  user_coupons.[N].coupon_id
    string    优惠券ID。
  user_coupons.[N].status
    integer    优惠券状态： 1：未激活2：可使用3：已使用4：已过期5：已回收
  user_coupons.[N].customer_id
    string    客户账号ID。
  user_coupons.[N].coupon_type
    integer    优惠券类别： 1：代金券4：现金券
  user_coupons.[N].measure_id
    integer    优惠券面额单位。 1：元。
  user_coupons.[N].face_value
    number    优惠券面值。
  user_coupons.[N].effective_time
    string    生效时间。 UTC时间，格式：yyyy-MM-dd'T'HH:mm:ss'Z'，如“2019-05-06T08:05:01Z”。
  user_coupons.[N].expire_time
    string    失效时间。 UTC时间，格式：yyyy-MM-dd'T'HH:mm:ss'Z'，如“2019-05-06T08:05:01Z”。
  user_coupons.[N].order_id
    string    订单ID。
  user_coupons.[N].promotion_plan_id
    string    促销计划ID。
  user_coupons.[N].promotion_plan_name
    string    促销计划名称。
  user_coupons.[N].promotion_plan_desc
    string    促销计划描述。
  user_coupons.[N].media_type
    integer    介质类型。 1：电子券2：纸质券
  user_coupons.[N].fetch_method
    integer    获取方式。 1：线上领取2：线上兑换3：线上发放4：线下获取5：事件赠送
  user_coupons.[N].use_limits.[N].use_limiti_info_id
    string    使用限制ID，主键。
  user_coupons.[N].use_limits.[N].limit_key
    string    折扣限制，key的取值请参考表4。
  user_coupons.[N].use_limits.[N].value1
    string    value1。
  user_coupons.[N].use_limits.[N].value2
    string    value2。
  user_coupons.[N].use_limits.[N].value_unit
    string    value单位。
  user_coupons.[N].use_limits.[N].limit_type
    string    限制类型。
  user_coupons.[N].use_limits.[N].promotion_plan_id
    string    促销计划ID。
  user_coupons.[N].active_time
    string    优惠券的激活时间。
  user_coupons.[N].last_used_time
    string    优惠券的使用时间。
  user_coupons.[N].promotion_id
    string    促销活动ID。
  user_coupons.[N].create_time
    string    优惠券的创建时间。
  user_coupons.[N].balance
    number    优惠券余额。
  user_coupons.[N].lock_order_id
    string    锁定优惠券的订单ID。 如果为老版本优惠券，该值为空。
  user_coupons.[N].is_frozen
    string    优惠券是否冻结。 0：否1：是 可用优惠券接口返回时不包括冻结状态的优惠券。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "total_count": 1,
  "user_coupons": [
    {
      "active_time": "2020-05-18T08:09:55Z",
      "balance": 1.11,
      "coupon_id": "CP200518080955A7LU",
      "coupon_type": 1,
      "create_time": "2020-05-18T08:09:55Z",
      "customer_id": "051b9c187500d5340f0cc00f45000440",
      "effective_time": "2020-04-08T08:53:05Z",
      "expire_time": "2021-04-30T15:59:59Z",
      "face_value": 1.11,
      "fetch_method": null,
      "is_frozen": "0",
      "last_used_time": null,
      "lock_order_id": "",
      "measure_id": 1,
      "media_type": null,
      "order_id": null,
      "promotion_id": null,
      "promotion_plan_desc": null,
      "promotion_plan_id": null,
      "promotion_plan_name": "华为云产品代金券",
      "status": 2,
      "use_limits": [
        {
          "limit_key": "simultaneousUseWithPromotionProduct",
          "limit_type": "=",
          "promotion_plan_id": null,
          "use_limiti_info_id": null,
          "value1": "1",
          "value2": null,
          "value_unit": null
        },
        {
          "limit_key": "cycleType",
          "limit_type": "=",
          "promotion_plan_id": null,
          "use_limiti_info_id": null,
          "value1": "1|2|5",
          "value2": null,
          "value_unit": null
        },
        {
          "limit_key": "cycleNum",
          "limit_type": "in",
          "promotion_plan_id": null,
          "use_limiti_info_id": null,
          "value1": "2,1,3||",
          "value2": null,
          "value_unit": null
        },
        {
          "limit_key": "couponClass",
          "limit_type": "=",
          "promotion_plan_id": null,
          "use_limiti_info_id": null,
          "value1": "0",
          "value2": null,
          "value_unit": null
        },
        {
          "limit_key": "simultaneousUseWithDiscountCoupon",
          "limit_type": "=",
          "promotion_plan_id": null,
          "use_limiti_info_id": null,
          "value1": "1",
          "value2": null,
          "value_unit": null
        },
        {
          "limit_key": "simultaneousUseWithPromotionDiscount",
          "limit_type": "=",
          "promotion_plan_id": null,
          "use_limiti_info_id": null,
          "value1": "1",
          "value2": null,
          "value_unit": null
        },
        {
          "limit_key": "usageTimes",
          "limit_type": "=",
          "promotion_plan_id": null,
          "use_limiti_info_id": null,
          "value1": "0",
          "value2": null,
          "value_unit": null
        },
        {
          "limit_key": "simultaneousUseWithEmpowerDiscount",
          "limit_type": "=",
          "promotion_plan_id": null,
          "use_limiti_info_id": null,
          "value1": "1",
          "value2": null,
          "value_unit": null
        },
        {
          "limit_key": "serviceTypeBlackList",
          "limit_type": null,
          "promotion_plan_id": null,
          "use_limiti_info_id": "CP200518080955A7LU",
          "value1": "hws.service.type.webscan,hws.service.type.cpts6",
          "value2": null,
          "value_unit": null
        }
      ]
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

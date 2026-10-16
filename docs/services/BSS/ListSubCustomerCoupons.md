# ListSubCustomerCoupons

伙伴可以查询自身的优惠券信息。

伙伴登录伙伴中心查询已发放代金券列表请参见[这里](https://support.huaweicloud.com/usermanual-bpconsole/zh-cn_topic_0072435101.html)，查看已下发代金券的内容。

- 云服务：BSS（BSS）
- 接口版本：v2
- 请求方式：`GET /v2/promotions/benefits/coupons`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --active_end_time
    optional    string    query    结束时间。UTC时间，格式：yyyy-MM-dd'T'HH:mm:ss'Z'，如“2019-05-06T08:05:01Z”。其中，HH范围是0～23，mm和ss范围是0～59。此参数不携带或携带值为空时，不作为筛选条件；不支持携带值为空串或携带值为null。
  --active_start_time
    optional    string    query    激活时间。UTC时间，格式：yyyy-MM-dd'T'HH:mm:ss'Z'，如“2019-05-06T08:05:01Z”。其中，HH范围是0～23，mm和ss范围是0～59。此参数不携带或携带值为空时，不作为筛选条件；不支持携带值为空串或携带值为null。
  --coupon_id
    optional    string    query    优惠券ID。此参数不携带或携带值为空时，不作为筛选条件；携带值为空串时，作为筛选条件。
  --coupon_type
    optional    integer    query    优惠券类型：1：代金券2：折扣券3：产品券4：现金券。此参数不携带或携带值为空或携带值为null时，不作为筛选条件；不支持携带值为空串。
  --indirect_partner_id
    optional    string    query    云经销商（二级经销商）ID。华为云总经销商（一级经销商）查询云经销商名下的优惠券时，需要携带该参数；除此之外，此参数不做处理。否则只能查询自己的优惠券列表。
  --limit
    optional    integer    query    查询的优惠券数量，默认值为10。
  --offset
    optional    integer    query    偏移量，从0开始。默认值为0。此参数需与limit联合使用，不支持单独使用。说明： offset用于分页处理，如不涉及分页，请使用默认值0。offset表示相对于满足条件的第一个数据的偏移量。如offset = 1，则返回满足条件的第二个数据至最后一个数据。例如，满足查询条件的结果共10条数据，limit取值为10，offset取值为1，则返回的数据为2~10，第一条数据不返回。
  --order_id
    optional    string    query    订单ID。此参数不携带或携带值为空时，不作为筛选条件；携带值为空串时，作为筛选条件。
  --promotion_plan_id
    optional    string    query    促销计划ID。此参数不携带或携带值为空时，不作为筛选条件；携带值为空串时，作为筛选条件。
  --source_id
    optional    string    query    发券来源，如果是合作伙伴发送的券，此处为伙伴ID。如果需要查询某个伙伴发放的券，可以在此处输入该伙伴ID。此参数不携带或携带值为空时，不作为筛选条件；携带值为空串时，作为筛选条件。
  --status
    optional    integer    query    客户优惠券实例状态：1：未激活2：待使用3：已使用4：已过期5：已回收。此参数不携带或携带值为空时，不作为筛选条件。 说明： 已使用、已过期和已回收优惠券，只返回12个月以内的数据。
```

## 请求示例

1. 执行 `hcloud BSS ListSubCustomerCoupons --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BSS ListSubCustomerCoupons --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "active_end_time": "value",
    "active_start_time": "value",
    "coupon_id": "value",
    "coupon_type": 1,
    "indirect_partner_id": "value",
    "limit": 1,
    "offset": 1,
    "order_id": "value",
    "promotion_plan_id": "value",
    "source_id": "value",
    "status": 1
  }
}
```

```bash
hcloud BSS ListSubCustomerCoupons --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    符合查询条件的总条数。
  user_coupons.[N].coupon_id
    string    优惠券实例ID。
  user_coupons.[N].coupon_code
    string    优惠券编码。
  user_coupons.[N].status
    integer    优惠券状态： 1：未激活2：待使用3：已使用4：已过期5：已回收
  user_coupons.[N].customer_id
    string    客户账号ID。
  user_coupons.[N].coupon_type
    integer    优惠券类型： 1：代金券2：折扣券3：产品券4：现金券
  user_coupons.[N].measure_id
    integer    度量单位。 1：元
  user_coupons.[N].face_value
    number    优惠券金额。
  user_coupons.[N].valid_time
    string    生效时间。 UTC时间，格式：yyyy-MM-dd'T'HH:mm:ss'Z'，如“2019-05-06T08:05:01Z”。
  user_coupons.[N].expire_time
    string    失效时间。 UTC时间，格式：yyyy-MM-dd'T'HH:mm:ss'Z'，如“2019-05-06T08:05:01Z”。
  user_coupons.[N].order_id
    string    订单ID。
  user_coupons.[N].promotion_plan_id
    string    促销计划ID。
  user_coupons.[N].plan_name
    string    促销计划名称。
  user_coupons.[N].plan_desc
    string    促销计划描述。
  user_coupons.[N].media_type
    integer    介质类型。 1：电子券2：纸质券
  user_coupons.[N].fetch_method
    integer    获取方式： 1：线上领取2：线上兑换3：线上发放4：线下获取5：事件赠送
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
    string    激活时间。 UTC时间，格式：yyyy-MM-dd'T'HH:mm:ss'Z'，如“2019-05-06T08:05:01Z”。
  user_coupons.[N].reserve_time
    string    使用时间。 UTC时间，格式：yyyy-MM-dd'T'HH:mm:ss'Z'，如“2019-05-06T08:05:01Z”。
  user_coupons.[N].promotion_id
    string    促销ID。
  user_coupons.[N].create_time
    string    创建时间。 UTC时间，格式：yyyy-MM-dd'T'HH:mm:ss'Z'，如“2019-05-06T08:05:01Z”。
  user_coupons.[N].coupon_version
    integer    优惠券版本： 1：老版本，老版本优惠券只能使用一次2：新版本，新版本优惠券可以反复使用
  user_coupons.[N].balance
    number    优惠券余额。单位：元。 如果为老版本优惠券，该值为空。
  user_coupons.[N].lock_order_id
    string    锁定优惠券的订单ID。 如果为老版本优惠券，该值为空。
  user_coupons.[N].coupon_usage
    string    优惠券用途。
  user_coupons.[N].is_frozen
    string    优惠券是否冻结： 0：否1：是
  user_coupons.[N].currency
    string    币种。 CNY：人民币
  user_coupons.[N].extend_param1
    string    扩展字段。
  user_coupons.[N].source_id
    string    发券来源。 如果是合作伙伴发送的券，此处为伙伴ID。如果是活动发券，此处为活动ID：云豆兑换优惠券：云豆计划ID累计送优惠券：累计送计划ID抽奖送优惠券：抽奖计划ID事件送优惠券：事件计划ID定制优惠券：创建人ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "user_coupons": [
    {
      "active_time": "2019-09-16T16:00:00Z",
      "balance": "100",
      "coupon_code": "CP19092406014086E3",
      "coupon_id": "CP19092406014086E3",
      "coupon_type": "1",
      "coupon_usage": "170719190603338056FEH60VIRWEP",
      "coupon_version": "2",
      "create_time": "2019-09-16T16:00:00Z",
      "currency": "USD",
      "customer_id": "c9e731c4663646988ef4cdb3122837b6",
      "expire_time": "2019-09-16T16:00:00Z",
      "extend_param1": "2019091702368200",
      "face_value": "100",
      "fetch_method": "1",
      "is_frozen": "0",
      "lock_order_id": "CS1904011928GIBHC",
      "measure_id": "1",
      "media_type": "1",
      "order_id": "CS1904011928GIBHC",
      "plan_desc": "532元优惠券desc",
      "plan_name": "532元优惠券name",
      "promotion_id": "promotionPlanId5322584",
      "promotion_plan_id": "promotionPlanId5322584",
      "reserve_time": "2019-09-16T16:00:00Z",
      "source_id": "c9e731c4663646988ef4cdb3122837b6",
      "status": "2",
      "use_limits": [
        {
          "limit_key": "simultaneousUseWithDiscountCoupon",
          "limit_type": "=",
          "promotion_plan_id": "promotionPlanId5322584",
          "use_limiti_info_id": "CP19092406014086E3",
          "value1": "1",
          "value2": "",
          "value_unit": ""
        }
      ],
      "valid_time": "2019-09-16T16:00:00Z"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

# ListOrderCouponsByOrderId

客户在伙伴销售平台支付待支付订单时，查询可使用的优惠券列表。

- 云服务：BSS（BSS）
- 接口版本：v2
- 请求方式：`GET /v2/orders/customer-orders/order-coupons`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --order_id
    required    string    query    订单ID。
```

## 请求示例

```bash
hcloud BSS ListOrderCouponsByOrderId --cli-profile=profileName --order_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    查询总数。
  user_coupons.[N].coupon_id
    string    优惠券实例ID。
  user_coupons.[N].coupon_code
    string    优惠券编码。
  user_coupons.[N].status
    integer    优惠券状态： 1：未激活2：待使用
  user_coupons.[N].coupon_type
    integer    优惠券类型。 1：代金券2：折扣券3：产品券4：现金券
  user_coupons.[N].measure_id
    integer    面额单位： 1：元。
  user_coupons.[N].face_value
    number    面值。
  user_coupons.[N].effective_time
    string    生效时间。 UTC时间，格式：yyyy-MM-dd'T'HH:mm:ss'Z'，如“2019-05-06T08:05:01Z”。
  user_coupons.[N].expire_time
    string    失效时间。 UTC时间，格式：yyyy-MM-dd'T'HH:mm:ss'Z'，如“2019-05-06T08:05:01Z”。
  user_coupons.[N].plan_name
    string    促销计划名称。
  user_coupons.[N].plan_desc
    string    促销计划描述。
  user_coupons.[N].use_limits.[N].use_limiti_info_id
    string    使用限制ID，主键。
  user_coupons.[N].use_limits.[N].limit_key
    string    折扣限制，key的取值请参考表5。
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
  user_coupons.[N].last_used_time
    string    上一次使用时间。 UTC时间，格式：yyyy-MM-dd'T'HH:mm:ss'Z'，如“2019-05-06T08:05:01Z”。
  user_coupons.[N].create_time
    string    创建时间。 UTC时间，格式：yyyy-MM-dd'T'HH:mm:ss'Z'，如“2019-05-06T08:05:01Z”。
  user_coupons.[N].coupon_version
    integer    优惠券版本。 1：老版本（包含三种：代金券、折扣券和奖金券）2：新版本（只有代金券）
  user_coupons.[N].balance
    number    余额。
  user_coupons.[N].used_by_order_id
    string    使用优惠券的订单ID。表示有订单正在使用这个优惠券，优惠券已被锁定，只有锁定优惠券的订单才能使用这个优惠券，其他订单不能使用该优惠券。
  user_coupons.[N].coupon_usage
    string    优惠券用途。
  user_coupons.[N].coupon_group
    integer    优惠券分组。 1：云商店发放的券2：华为云券-1024-专用代金券3：华为云券-使用限制-抵扣硬件的券0：华为云服务券（排除上述取值之外的券）
  coupon_max_use_quantity.[N].coupon_type
    integer    优惠券类型。 1：代金券2：折扣券3：产品券4：现金券
  coupon_max_use_quantity.[N].coupon_group
    integer    优惠券分组。 1：云商店发放的券2：华为云券-1024-专用代金券3：华为云券-使用限制-抵扣硬件的券0：华为云服务券（排除上述取值之外的券）
  coupon_max_use_quantity.[N].use_quantity_value
    integer    优惠券使用数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "coupon_max_use_quantity": [
    {
      "coupon_group": 0,
      "coupon_type": 1,
      "use_quantity_value": 3
    },
    {
      "coupon_group": 3,
      "coupon_type": 1,
      "use_quantity_value": 4
    },
    {
      "coupon_group": 1,
      "coupon_type": 1,
      "use_quantity_value": 2
    }
  ],
  "user_coupons": [
    {
      "active_time": "2020-04-24T12:16:55Z",
      "balance": 10,
      "coupon_code": "",
      "coupon_group": 1,
      "coupon_id": "CP1*****4VC8",
      "coupon_type": "301",
      "coupon_usage": "null",
      "coupon_version": 2,
      "create_time": "2020-04-24T12:16:55Z",
      "effective_time": "2021-04-29T15:59:59Z",
      "expire_time": "2021-04-30T15:59:59Z",
      "face_value": "100",
      "last_used_time": "",
      "measure_id": "1",
      "plan_desc": "",
      "plan_name": "华为云产品代金券",
      "status": "2",
      "use_limits": [
        {
          "limit_key": "simultaneousUseWithDiscountCoupon",
          "limit_type": "",
          "promotion_plan_id": "",
          "use_limiti_info_id": "",
          "value1": "1",
          "value2": "",
          "value_unit": ""
        }
      ],
      "used_by_order_id": ""
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

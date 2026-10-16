# ListMultiAccountRetrieveCoupons

企业主账号在自建平台查询企业子账号的可回收优惠券。

>![](public_sys-resources/icon-note.gif) **说明：** 
>-   仅支持华为发放的测试类、商务类、活动类代金券。

- 云服务：BSS（BSS）
- 接口版本：v2
- 请求方式：`GET /v2/enterprises/multi-accounts/retrieve-coupons`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --sub_customer_id
    required    string    query    企业子账户的账号ID。
  --limit
    optional    integer    query    每次查询条数，默认值为10。此参数不携带或携带值为空或携带值为null时，取默认值0；不支持携带值为空串。
  --offset
    optional    integer    query    偏移量，默认值为0。此参数不携带或携带值为空或携带值为null时，取默认值0；不支持携带值为空串。
```

## 请求示例

```bash
hcloud BSS ListMultiAccountRetrieveCoupons --cli-profile=profileName --sub_customer_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    记录条数。
  avail_retrieve_coupons.[N].coupon_id
    string    主优惠券ID。
  avail_retrieve_coupons.[N].plan_name
    string    促销计划名称。
  avail_retrieve_coupons.[N].sub_coupon_id
    string    子优惠券ID。主优惠券拨款后生成的子优惠券ID。
  avail_retrieve_coupons.[N].balance
    string    优惠券余额。单位为元
  avail_retrieve_coupons.[N].effective_time
    string    生效时间。 UTC时间，格式：yyyy-MM-dd'T'HH:mm:ss'Z'，如“2019-05-06T08:05:01Z”。
  avail_retrieve_coupons.[N].expire_time
    string    失效时间。 UTC时间，格式：yyyy-MM-dd'T'HH:mm:ss'Z'，如“2019-05-06T08:05:01Z”。
  avail_retrieve_coupons.[N].use_limits.[N].use_limiti_info_id
    string    使用限制ID，主键。
  avail_retrieve_coupons.[N].use_limits.[N].limit_key
    string    折扣限制，key的取值请参考表4。
  avail_retrieve_coupons.[N].use_limits.[N].value1
    string    value1。
  avail_retrieve_coupons.[N].use_limits.[N].value2
    string    value2。
  avail_retrieve_coupons.[N].use_limits.[N].value_unit
    string    value单位。
  avail_retrieve_coupons.[N].use_limits.[N].limit_type
    string    限制类型。
  avail_retrieve_coupons.[N].use_limits.[N].promotion_plan_id
    string    促销计划ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "avail_retrieve_coupons": [
    {
      "balance": "10",
      "coupon_id": "CP19092406014086E3",
      "effective_time": "2019-09-16T16:00:00Z",
      "expire_time": "2019-09-16T16:00:00Z",
      "plan_name": "华为云产品代金券",
      "source_coupon_id": "CP19092406014086E4",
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
      ]
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

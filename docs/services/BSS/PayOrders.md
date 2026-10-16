# PayOrders

客户可以对待支付状态的包年/包月产品订单进行支付。

客户登录费用中心支付包年包月产品的待支付订单请单击[这里](https://support.huaweicloud.com/usermanual-billing/zh-cn_topic_0031512547.html)。

>![](public_sys-resources/icon-note.gif) **说明：** 
>-   API支持月度结算和余额支付两种支付方式，月度结算优先。
>-   余额支付包括现金账户和信用账户两种支付方式，如果两个账户都有余额，则优先现金账户支付。
>-   同时使用订单折扣和优惠券的互斥规则如下：
>    -   如果优惠券的限制属性上存在simultaneousUseWithEmpowerDiscount字段，并且值为0，则折扣和优惠券不能同时使用。
>    -   如果优惠券的限制属性上存在minConsumeDiscount字段，当折扣ID包含的所有订单项上的折扣率discount\_ratio都小于minConsumeDiscount字段时，则折扣ID和优惠券不能同时使用。

- 云服务：BSS（BSS）
- 接口版本：v2
- 请求方式：`POST /v3/orders/customer-orders/pay`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --order_id
    required    string    body    订单编号。 取值为调用“查询订单列表”接口时响应消息中的“order_id”字段的值或调用“续订包年/包月资源”接口时响应消息“order_ids”中的订单ID。
  --use_coupon
    required    string    body    本次订单支付是否使用优惠券。传递“YES”时，coupon_infos字段必选，传递“NO”时，会忽略coupon_infos字段的传值。 使用优惠券：YES，不使用优惠券：NO
  --use_discount
    required    string    body    本次订单支付是否使用折扣。传递“YES”时，discount_infos字段必选，传递“NO”时，会忽略discount_infos字段的传值。 使用折扣：YES，不使用折扣：NO
  --coupon_infos.[N].id
    optional    string    body    优惠券ID。
  --coupon_infos.[N].type
    optional    integer    body    优惠券类型：300:折扣券 301:促销代金券 302:促销现金券 303:促销储值卡
  --discount_infos.[N].id
    optional    string    body    折扣ID。
  --discount_infos.[N].type
    optional    integer    body    折扣类型： 0：促销折扣2：商务优惠3：合作伙伴授予折扣 说明： 订单支付时，如果包含609折扣（订单调价折扣），则必须使用，不能再更换折扣类型。
```

## 请求示例

1. 执行 `hcloud BSS PayOrders --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BSS PayOrders --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "coupon_infos": [
      {
        "id": "value",
        "type": 1
      }
    ],
    "discount_infos": [
      {
        "id": "value",
        "type": 1
      }
    ],
    "order_id": "value",
    "use_coupon": "value",
    "use_discount": "value"
  }
}
```

```bash
hcloud BSS PayOrders --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

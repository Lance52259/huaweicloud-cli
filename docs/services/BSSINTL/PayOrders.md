# PayOrders

客户可以对待支付状态的包年/包月产品订单进行支付

- 云服务：BSSINTL（BSSINTL）
- 接口版本：v2
- 请求方式：`POST /v3/orders/customer-orders/pay`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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
    optional    integer    body    折扣类型。取值为 0：促销折扣 2：商务优惠 3：合作伙伴授予折扣 609：订单调价折扣 说明： 订单支付时，如果包含609折扣（订单调价折扣），则必须使用，不能再更换折扣类型。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud BSSINTL PayOrders --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BSSINTL PayOrders --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "coupon_infos": [
      {
        "id": "",
        "type": ""
      }
    ],
    "discount_infos": [
      {
        "id": "",
        "type": ""
      }
    ],
    "order_id": "CS20052715001E4CR",
    "use_coupon": "YES",
    "use_discount": "YES"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud BSSINTL PayOrders --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

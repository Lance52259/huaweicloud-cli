# ListOrderDiscounts

功能描述：功能介绍客户在伙伴销售平台支付待支付订单时，查询可使用的折扣。只返回商务合同折扣和伙伴授权折扣客户在客户自建平台查看订单可用的优惠券列表。

- 云服务：BSSINTL（BSSINTL）
- 接口版本：v2
- 请求方式：`GET /v2/orders/customer-orders/order-discounts`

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
hcloud BSSINTL ListOrderDiscounts --cli-profile=profileName --order_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  discounts.[N].discount_id
    string    订单的可用折扣ID。 支付订单时，输入该参数的值，即可使用折扣。
  discounts.[N].discount_value
    string    折扣率或者满减值，如果折扣模式是一口价，这个值为空。
  discounts.[N].discount_type
    integer    折扣类型，取值为 0：促销折扣；1：合同折扣；2：商务优惠；3：合作伙伴授予折扣；609：订单调价折扣
  discounts.[N].orders.[N].order_id
    string    可使用折扣的订单ID。
  discounts.[N].orders.[N].order_line_items.[N].order_line_item_ids.[N]
    array<string>    可使用相同折扣的订单项合并后的订单项ID列表。 相同产品、相同规格（对于线性产品）、相同最终价格（例如，严选产品改价）的订单项将进行合并。
  discounts.[N].orders.[N].order_line_items.[N].discount_mode
    integer    订单可用折扣的模式。 0：折扣 1：一口价 2：满减
  discounts.[N].orders.[N].order_line_items.[N].discount_amount
    number    订单可用的折扣金额（即减免金额）。
  discounts.[N].orders.[N].order_line_items.[N].discount_ratio
    number    订单可用的折扣比例。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "discounts": [
    {
      "discount_id": "PDP2011260815047721TYT48G0BA02EI",
      "discount_type": 0,
      "discount_value": "0.9",
      "orders": [
        {
          "order_id": "CS2011091132EMKL9",
          "order_line_items": [
            {
              "discount_amount": null,
              "discount_mode": 0,
              "discount_ratio": 0.9,
              "order_line_item_ids": [
                "CS2011091132EMKL9-000002"
              ]
            },
            {
              "discount_amount": null,
              "discount_mode": 0,
              "discount_ratio": 0.9,
              "order_line_item_ids": [
                "CS2011091132EMKL9-000001"
              ]
            }
          ]
        }
      ]
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

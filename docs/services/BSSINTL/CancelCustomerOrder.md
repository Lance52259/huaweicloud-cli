# CancelCustomerOrder

功能描述：客户可以对待支付的订单进行取消操作

- 云服务：BSSINTL（BSSINTL）
- 接口版本：v2
- 请求方式：`PUT /v2/orders/customer-orders/cancel`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --order_id
    required    string    body    订单ID。 取值为调用“查询订单列表”接口时响应消息中的“order_id”字段的值。
```

## 请求示例

```bash
hcloud BSSINTL CancelCustomerOrder --cli-profile=profileName --order_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

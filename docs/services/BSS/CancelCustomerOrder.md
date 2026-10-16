# CancelCustomerOrder

客户可以对待支付的订单进行取消操作。

客户登录费用中心取消包年包月产品的待支付订单请单击[这里](https://support.huaweicloud.com/usermanual-billing/zh-cn_topic_0031465730.html)。

>![](public_sys-resources/icon-note.gif) **说明：** 
>只有订单状态是“待支付”的时候，才能取消订单。

- 云服务：BSS（BSS）
- 接口版本：v2
- 请求方式：`PUT /v2/orders/customer-orders/cancel`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --order_id
    required    string    body    订单ID。 取值为调用“查询订单列表”接口时响应消息中的“order_id”字段的值。
```

## 请求示例

```bash
hcloud BSS CancelCustomerOrder --cli-profile=profileName --order_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

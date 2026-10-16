# ShowOrderDetails

查询订单详情

- 云服务：Marketplace（Marketplace）
- 接口版本：v1
- 请求方式：`POST /api/mkp-openapi-public/global/v1/order-detail/query`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --order_id
    required    string    body    订单号
```

## 请求示例

```bash
hcloud Marketplace ShowOrderDetails --cli-profile=profileName --order_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error_code
    string    返回码
  error_msg
    string    返回描述
  data.order_id
    string    订单id
  data.base_order_id
    string    父订单id
  data.order_type
    integer    订单类型
  data.status
    integer    订单状态
  data.currency_after_discount
    number    订单优惠后金额
  data.measure_id
    integer    订单金额度量单位
  data.create_time
    string    订单创建时间
  data.update_time
    string    更新时间
  data.payment_time
    string    支付时间
  data.service_types
    string    云服务类型
  data.order_actual_amount
    number    订单实际支付金额，浮点数精度为：小数点后两位。
  data.order_payable_amount
    number    订单应付金额，浮点数精度为：小数点后两位。
  data.order_amount
    number    订单金额，浮点数精度为：小数点后两位。
  data.customer_id
    string    客户id
  data.customer_name
    string    客户账户名
  data.channel_code
    string    下单渠道码
  data.order_line_items.[N].order_line_item_id
    string    订单行id
  data.order_line_items.[N].order_id
    string    订单id
  data.order_line_items.[N].product_name
    string    产品名称
  data.order_line_items.[N].offering_id
    string    商品id
  data.order_line_items.[N].period_type
    string    周期类型
  data.order_line_items.[N].period_num
    string    周期数量
  data.order_line_items.[N].currency_after_discount
    string    订单优惠后金额
  data.order_line_items.[N].charging_mode
    string    计费模式
  data.order_line_items.[N].resource_size
    number    资源规格大小，例如购买的商品包含线性属性：用户数
  data.order_line_items.[N].resource_measure_id
    integer    资源规格度量标识，枚举值如下：15：Mbps（购买带宽时使用）17：GB（购买云硬盘时使用）14：个/次 58：路
  data.order_line_items.[N].subscription_num
    integer    订购的产品实例数量
  data.order_line_items.[N].status
    integer    履行成功=1 履行失败=2 处理中=3 已取消=4 待付款=6 待审核=7 已退订=8 待退订=9
  data.aggregate_resource_infos.[N].main_resource_info.resource_id
    string    主资源id
  data.aggregate_resource_infos.[N].main_resource_info.resource_name
    string    主资源名称
  data.aggregate_resource_infos.[N].main_resource_info.region_code
    string    区域
  data.aggregate_resource_infos.[N].resource_transaction_log.[N].log_id
    string    日志id
  data.aggregate_resource_infos.[N].resource_transaction_log.[N].resource_id
    string    资源id
  data.aggregate_resource_infos.[N].resource_transaction_log.[N].order_id
    string    订单id
  data.aggregate_resource_infos.[N].resource_transaction_log.[N].order_line_item_id
    string    订单行id
  data.aggregate_resource_infos.[N].resource_transaction_log.[N].action_name
    string    动作名称
  data.aggregate_resource_infos.[N].resource_transaction_log.[N].status_name
    string    状态名称
  data.aggregate_resource_infos.[N].resource_transaction_log.[N].create_time
    string    创建时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务暂无内置错误码数据。

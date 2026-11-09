# ListOrders

查询订单列表

- 云服务：Marketplace（Marketplace）
- 接口版本：v1
- 请求方式：`POST /api/mkp-openapi-public/global/v1/query-orders`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --start_time
    required    string    body    开始时间
  --end_time
    optional    string    body    结束时间
  --limit
    optional    integer    body    分页参数，分页大小，最大100
  --offset
    optional    integer    body    分页参数，记录偏移量，从0开始
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Marketplace ListOrders --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Marketplace ListOrders --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "end_time": "string",
    "limit": 0,
    "offset": 0,
    "start_time": "string"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Marketplace ListOrders --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error_code
    string    返回码
  error_msg
    string    返回描述
  data.total_count
    integer    订单总数
  data.orders.[N].order_id
    string    订单id
  data.orders.[N].base_order_id
    string    父订单id
  data.orders.[N].order_type
    integer    订单类型
  data.orders.[N].status
    integer    订单状态
  data.orders.[N].currency_after_discount
    number    订单优惠后金额
  data.orders.[N].measure_id
    integer    订单金额度量单位
  data.orders.[N].create_time
    string    订单创建时间
  data.orders.[N].update_time
    string    更新时间
  data.orders.[N].payment_time
    string    支付时间
  data.orders.[N].service_types
    string    云服务类型
  data.orders.[N].order_actual_amount
    number    订单实际支付金额，浮点数精度为：小数点后两位。
  data.orders.[N].order_payable_amount
    number    订单应付金额，浮点数精度为：小数点后两位。
  data.orders.[N].order_amount
    number    订单金额，浮点数精度为：小数点后两位。
  data.orders.[N].customer_id
    string    客户id
  data.orders.[N].customer_name
    string    客户账户名
  data.orders.[N].channel_code
    string    下单渠道码
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务暂无内置错误码数据。

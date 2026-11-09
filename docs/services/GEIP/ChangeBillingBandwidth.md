# ChangeBillingBandwidth

包周期全域公网带宽更改规格下单接口，租户token调用

- 云服务：GEIP（GEIP）
- 接口版本：v3
- 请求方式：`POST /v3/{{domain_id}}/geip/billing/internet-bandwidths/{{internet_bandwidth_id}}/change`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    租户账号ID，获取租户账号ID请参见[租户账号ID](https://support.huaweicloud.com/api-iam/iam_17_0002.html)
  --internet_bandwidth_id
    required    string    path    全域公网带宽的ID
  --internet_bandwidth.description
    optional    string    body    全域公网带宽描述信息
  --internet_bandwidth.name
    optional    string    body    全域公网带宽名称
  --internet_bandwidth.period_param.cloud_service_console_url
    optional    string    body    订单完成后的console跳转页面url
  --internet_bandwidth.period_param.is_auto_pay
    optional    boolean    body    下单订购后，是否自动从客户的账户中支付，而不需要客户手动去进行支付；如果为空，系统默认是‘非自动支付’：true：是（自动支付）;false：否（默认值，需要客户手动去支付）
  --internet_bandwidth.period_param.is_effect_immediately
    optional    boolean    body    是即使升降配，还是续费升降配。如果为空，系统默认是‘续费升降配’：true-（即时升降配）；false-（续费升降配）
  --internet_bandwidth.period_param.period_num
    optional    integer    body    付费周期1-9。is_effect_immediately=false时有效，且必选
  --internet_bandwidth.period_param.period_type
    optional    string    body    付费周期类型。is_effect_immediately=false时有效, 且必选
  --internet_bandwidth.period_param.promotion_info
    optional    string    body    折扣信息
  --internet_bandwidth.size
    optional    integer    body    全域公网带宽大小（出云方向）
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GEIP ChangeBillingBandwidth --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GEIP ChangeBillingBandwidth --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "internet_bandwidth": {
      "description": "string",
      "name": "string",
      "period_param": {
        "cloud_service_console_url": "string",
        "is_auto_pay": true,
        "is_effect_immediately": true,
        "period_num": 0,
        "period_type": "month",
        "promotion_info": "string"
      },
      "size": 0
    }
  },
  "path": {
    "domain_id": "value",
    "internet_bandwidth_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GEIP ChangeBillingBandwidth --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  request_id
    string    本次请求的编号
  order_id
    string    订单ID
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "order_id": "string",
  "request_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

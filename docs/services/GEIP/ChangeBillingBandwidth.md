# ChangeBillingBandwidth

包周期全域公网带宽更改规格下单接口，租户token调用

- 云服务：GEIP（GEIP）
- 接口版本：v3
- 请求方式：`POST /v3/{{domain_id}}/geip/billing/internet-bandwidths/{{internet_bandwidth_id}}/change`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    -
  --internet_bandwidth_id
    required    string    path    -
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

1. 执行 `hcloud GEIP ChangeBillingBandwidth --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GEIP ChangeBillingBandwidth --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "internet_bandwidth": {
      "description": "value",
      "name": "value",
      "period_param": {
        "cloud_service_console_url": "value",
        "is_auto_pay": true,
        "is_effect_immediately": true,
        "period_num": 1,
        "period_type": "value",
        "promotion_info": "value"
      },
      "size": 1
    }
  },
  "path": {
    "domain_id": "value",
    "internet_bandwidth_id": "value"
  }
}
```

```bash
hcloud GEIP ChangeBillingBandwidth --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  order_id
    string    订单ID
  request_id
    string    本次请求的编号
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

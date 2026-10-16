# ChangeToBillingBandwidth

全域公网带宽按需转包下单接口

- 云服务：GEIP（GEIP）
- 接口版本：v3
- 请求方式：`PUT /v3/{{domain_id}}/geip/billing/internet-bandwidths/change-to-period`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    -
  --internet_bandwidth.period_param.is_auto_pay
    optional    boolean    body    是否支持自动扣费
  --internet_bandwidth.period_param.is_auto_renew
    optional    boolean    body    是否支持自动续费
  --internet_bandwidth.period_param.period_num
    optional    integer    body    付费周期1-9
  --internet_bandwidth.period_param.period_type
    optional    string    body    付费周期类型
  --internet_bandwidth.resource_ids.[N]
    optional    array<string>    body    待转包的公网带宽id列表
```

## 请求示例

1. 执行 `hcloud GEIP ChangeToBillingBandwidth --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GEIP ChangeToBillingBandwidth --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "internet_bandwidth": {
      "period_param": {
        "is_auto_pay": true,
        "is_auto_renew": true,
        "period_num": 1,
        "period_type": "value"
      },
      "resource_ids": [
        {}
      ]
    }
  },
  "path": {
    "domain_id": "value"
  }
}
```

```bash
hcloud GEIP ChangeToBillingBandwidth --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  order_id
    string    订单ID
  request_id
    string    本次请求的编号
  resource_ids
    array    批创的资源ID列表
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "order_id": "string",
  "request_id": "string",
  "resource_ids": [
    "string"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

# ChangeToBillingBandwidth

全域公网带宽按需转包下单接口

- 云服务：GEIP（GEIP）
- 接口版本：v3
- 请求方式：`PUT /v3/{{domain_id}}/geip/billing/internet-bandwidths/change-to-period`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    租户账号ID，获取租户账号ID请参见[租户账号ID](https://support.huaweicloud.com/api-iam/iam_17_0002.html)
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

1. **获取操作参数JSON骨架**

执行 `hcloud GEIP ChangeToBillingBandwidth --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GEIP ChangeToBillingBandwidth --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "internet_bandwidth": {
      "period_param": {
        "is_auto_pay": true,
        "is_auto_renew": true,
        "period_num": 0,
        "period_type": "month"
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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GEIP ChangeToBillingBandwidth --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    本次请求的编号
  order_id
    string    订单ID
  resource_ids.[N]
    array<string>    公网带宽ID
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

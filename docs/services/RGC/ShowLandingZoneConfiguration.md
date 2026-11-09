# ShowLandingZoneConfiguration

查询当前客户的Landing Zone的所有配置。

- 云服务：RGC（RGC）
- 接口版本：v1
- 请求方式：`GET /v1/landing-zone/configuration`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
```

## 请求示例

```bash
hcloud RGC ShowLandingZoneConfiguration --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  common_configuration.home_region
    string    主区域名。
  common_configuration.cloud_trail_type
    boolean    CTS配置状态。
  common_configuration.identity_center_status
    string    是否设置Landing Zone的identity center。
  common_configuration.organization_structure_type
    string    设置organization的类型。STANDARD和NON_STANDARD。
  logging_configuration.logging_bucket_name
    string    日志桶名称。
  logging_configuration.access_logging_bucket.retention_days
    integer    桶保留天数。
  logging_configuration.access_logging_bucket.enable_multi_az
    boolean    是否允许多AZ存储。
  logging_configuration.logging_bucket.retention_days
    integer    桶保留天数。
  logging_configuration.logging_bucket.enable_multi_az
    boolean    是否允许多AZ存储。
  organization_structure.[N].organizational_unit_name
    string    注册OU名称。
  organization_structure.[N].organizational_unit_type
    string    可设置的注册OU类型。包括核心注册OU和自定义注册OU。
  organization_structure.[N].accounts.[N].account_name
    string    纳管账号名称。
  organization_structure.[N].accounts.[N].account_id
    string    纳管账号的唯一标识符（ID）。
  organization_structure.[N].accounts.[N].account_type
    string    纳管账号类型。类型包括LOGGING，SECURITY。
  regions.[N].region
    string    区域名字。
  regions.[N].region_configuration_status
    string    区域状态。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "common_configuration": {
    "cloud_trail_type": true,
    "home_region": "string"
  },
  "logging_configuration": {
    "access_logging_bucket": {
      "retention_days": 5475
    },
    "logging_bucket": {
      "retention_days": 5475
    }
  },
  "organization_structure": [
    {
      "accounts": [
        {
          "account_name": "string",
          "account_type": "LOGGING"
        }
      ],
      "organizational_unit_name": "string",
      "organizational_unit_type": "CORE"
    }
  ],
  "regions": [
    {
      "region": "string",
      "region_configuration_status": "ENABLED"
    }
  ]
}
```
### 错误响应示例（HTTP 403）

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

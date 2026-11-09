# SetupLandingZone

在当前区域创建或者更新Landing Zone。

- 云服务：RGC（RGC）
- 接口版本：v1
- 请求方式：`POST /v1/landing-zone/setup`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --home_region
    required    string    body    主区域。
  --organization_structure.[N].organizational_unit_type
    required    string    body    可设置的注册OU类型。包括核心注册OU和自定义注册OU。
  --region_configuration_list.[N].region
    required    string    body    区域名字。
  --region_configuration_list.[N].region_configuration_status
    required    string    body    区域状态。
  --setup_landing_zone_action_type
    required    string    body    设置Landing Zone的类型。包括CREATE、REPAIR以及UPDATE。
  --baseline_version
    optional    string    body    基线版本
  --cloud_trail_type
    optional    boolean    body    是否允许设置组织汇聚。
  --deny_ungoverned_regions
    optional    boolean    body    是否允许区域拒绝，默认false。
  --identity_center_status
    optional    string    body    是否设置Landing Zone的identity center。
  --identity_store_email
    optional    string    body    管理员纳管账号创建Identity Center用户所用邮箱。
  --kms_key_id
    optional    string    body    加密字段。
  --logging_configuration.access_logging_bucket.enable_multi_az
    optional    boolean    body    是否允许多AZ存储。
  --logging_configuration.access_logging_bucket.retention_days
    optional    integer    body    桶保留天数。
  --logging_configuration.logging_bucket.enable_multi_az
    optional    boolean    body    是否允许多AZ存储。
  --logging_configuration.logging_bucket.retention_days
    optional    integer    body    桶保留天数。
  --logging_configuration.logging_bucket_name
    optional    string    body    日志桶名称。
  --organization_structure.[N].accounts.[N].account_email
    optional    string    body    纳管账号邮箱。
  --organization_structure.[N].accounts.[N].account_id
    optional    string    body    纳管账号的唯一标识符（ID）。
  --organization_structure.[N].accounts.[N].account_name
    optional    string    body    纳管账号名称。
  --organization_structure.[N].accounts.[N].account_type
    optional    string    body    纳管账号类型。类型包括LOGGING，SECURITY。
  --organization_structure.[N].accounts.[N].phone
    optional    string    body    手机号码。
  --organization_structure.[N].organizational_unit_name
    optional    string    body    注册OU名称。
  --organization_structure_type
    optional    string    body    设置organization的类型。STANDARD和NON_STANDARD。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud RGC SetupLandingZone --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RGC SetupLandingZone --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "baseline_version": "string",
    "cloud_trail_type": true,
    "deny_ungoverned_regions": true,
    "home_region": "string",
    "identity_center_status": "ENABLE",
    "identity_store_email": "string",
    "kms_key_id": "string",
    "logging_configuration": {
      "access_logging_bucket": {
        "enable_multi_az": true,
        "retention_days": 0
      },
      "logging_bucket": {
        "enable_multi_az": true,
        "retention_days": 0
      },
      "logging_bucket_name": "string"
    },
    "organization_structure": [
      {
        "accounts": [
          {
            "account_email": "string",
            "account_id": "string",
            "account_name": "string",
            "account_type": "LOGGING",
            "phone": "string"
          }
        ],
        "organizational_unit_name": "string",
        "organizational_unit_type": "CORE"
      }
    ],
    "organization_structure_type": "STANDARD",
    "region_configuration_list": [
      {
        "region": "string",
        "region_configuration_status": "ENABLED"
      }
    ],
    "setup_landing_zone_action_type": "CREATE"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud RGC SetupLandingZone --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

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

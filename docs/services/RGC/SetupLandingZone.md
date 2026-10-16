# SetupLandingZone

在当前区域创建或者更新Landing Zone。

- 云服务：RGC（RGC）
- 接口版本：v1
- 请求方式：`POST /v1/landing-zone/setup`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud RGC SetupLandingZone --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RGC SetupLandingZone --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "baseline_version": "value",
    "cloud_trail_type": true,
    "deny_ungoverned_regions": true,
    "home_region": "value",
    "identity_center_status": "value",
    "identity_store_email": "value",
    "kms_key_id": "value",
    "logging_configuration": {
      "access_logging_bucket": {
        "enable_multi_az": true,
        "retention_days": 1
      },
      "logging_bucket": {
        "enable_multi_az": true,
        "retention_days": 1
      },
      "logging_bucket_name": "value"
    },
    "organization_structure": [
      {
        "accounts": [
          {
            "account_email": "value",
            "account_id": "value",
            "account_name": "value",
            "account_type": "value",
            "phone": "value"
          }
        ],
        "organizational_unit_name": "value",
        "organizational_unit_type": "value"
      }
    ],
    "organization_structure_type": "value",
    "region_configuration_list": [
      {
        "region": "value",
        "region_configuration_status": "value"
      }
    ],
    "setup_landing_zone_action_type": "value"
  }
}
```

```bash
hcloud RGC SetupLandingZone --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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

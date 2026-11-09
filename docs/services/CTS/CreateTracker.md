# CreateTracker

云审计服务开通后系统会自动创建一个追踪器，用来关联系统记录的所有操作。目前，一个云账户在一个Region下支持创建一个管理类追踪器和多个数据类追踪器。
云审计服务支持在管理控制台查询近7天内的操作记录。如需保存更长时间的操作记录，您可以在创建追踪器之后通过对象存储服务（Object Storage Service，以下简称OBS）将操作记录实时保存至OBS桶中。

- 云服务：CTS（CTS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/tracker`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --tracker_name
    required    string    body    标识追踪器名称。
    当"tracker_type"参数值为"system"时该参数为默认值"system"。
    当"tracker_type"参数值为"data"时该参数需要指定追踪器名称"。
  --tracker_type
    required    string    body    标识追踪器类型。
    目前支持系统追踪器类型有管理类追踪器(system)和数据类追踪器(data)。
    数据类追踪器和管理类追踪器共同参数有：is_lts_enabled, obs_info;
    管理类追踪器参数：is_support_trace_files_encryption, kms_id, is_support_validate, is_support_validate;
    数据类追踪器参数：tracker_name, data_bucket。
  --agency_name
    optional    string    body    云服务委托名称。
    参数值为"cts_admin_trust"时，创建追踪器会自动创建一个云服务委托：cts_admin_trust。
  --data_bucket.data_bucket_name
    optional    string    body    数据类追踪器追踪对象的桶名。
    - 当启用或者停用数据类追踪器时，该参数为必选。
    - 管理类追踪器无此参数。
    - 追踪器一旦创建追踪桶无法修改。
  --data_bucket.data_event.[N]
    optional    array<string>    body    数据类追踪器追踪的操作类型。
    - 当启用或者停用数据类追踪器时，该参数为必选。
    - 管理类追踪器无此参数。
  --is_lts_enabled
    optional    boolean    body    是否打开事件分析。
  --is_organization_tracker
    optional    boolean    body    是否应用到我的组织。
    只针对管理类追踪器。设置为true时，ORG组织下所有成员当前区域的审计日志会转储到该追踪器配置的OBS桶或者LTS日志流，但是事件列表界面不支持查看其它组织成员的审计日志。
  --is_support_trace_files_encryption
    optional    boolean    body    事件文件转储加密功能开关。
    当"tracker_type"参数值为"system"时该参数值有效。
    该参数必须与kms_id参数同时使用。
  --is_support_validate
    optional    boolean    body    事件文件转储时是否打开事件文件校验。
    当"tracker_type"参数值为"system"时该参数值有效。
  --kms_id
    optional    string    body    事件文件转储加密所采用的秘钥id（从KMS获取）。
    当"tracker_type"参数值为"system"时该参数值有效。
    当"is_support_trace_files_encryption"参数值为“是”时，此参数为必选项。
  --management_event_selector.exclude_service.[N]
    optional    array<string>    body    标识不转储的云服务名称。
    目前只支持设置为KMS，表示屏蔽KMS服务的createDatakey事件。
  --obs_info.bucket_lifecycle
    optional    integer    body    标识配置桶内对象存储周期。
    当"tracker_type"参数值为"data"时该参数值有效。
  --obs_info.bucket_name
    optional    string    body    标识OBS桶名称。由数字或字母开头，支持小写字母、数字、“-”、“.”，长度为3～63个字符。
  --obs_info.compress_type
    optional    string    body    压缩类型。包括不压缩（json），压缩（gzip）两种状态。默认为gzip格式。
  --obs_info.file_prefix_name
    optional    string    body    标识需要存储于OBS的日志文件前缀，0-9，a-z，A-Z，'-'，'.'，'_'长度为0～64字符。
  --obs_info.is_obs_created
    optional    boolean    body    是否支持新建OBS桶。
      值为“true”时，表示新创建OBS桶存储事件文件；
      值为“false”时，选择已存在的OBS桶存储事件文件。
  --obs_info.is_sort_by_service
    optional    boolean    body    路径按云服务划分，打开后转储文件路径中将增加云服务名。默认为true。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CTS CreateTracker --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CTS CreateTracker --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "agency_name": "cts_admin_trust",
    "data_bucket": {
      "data_bucket_name": "string",
      "data_event": [
        {}
      ]
    },
    "is_lts_enabled": true,
    "is_organization_tracker": true,
    "is_support_trace_files_encryption": true,
    "is_support_validate": true,
    "kms_id": "13a4207c-7abe-4b68-8510-16b84c3b5504",
    "management_event_selector": {
      "exclude_service": [
        {}
      ]
    },
    "obs_info": {
      "bucket_lifecycle": "30",
      "bucket_name": "obs-f1da",
      "compress_type": "gzip",
      "file_prefix_name": "yO8Q",
      "is_obs_created": "true",
      "is_sort_by_service": true
    },
    "tracker_name": "data-tracker-name",
    "tracker_type": "system"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CTS CreateTracker --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  id
    string    追踪器唯一标识。
  create_time
    integer    追踪器创建时间戳。
  kms_id
    string    事件文件转储加密所采用的秘钥id（从KMS获取）。
    当"tracker_type"参数值为"system"和"is_support_trace_files_encryption"参数值为“是”时，此参数为必选项。
  is_support_validate
    boolean    是否打开事件文件校验。当前环境仅"tracker_type"参数值为"system"时支持该功能。
  is_organization_tracker
    boolean    是否应用到我的组织。
    只针对管理类追踪器。设置为true时，ORG组织下所有成员当前区域的审计日志会转储到该追踪器配置的OBS桶或者LTS日志流，但是事件列表界面不支持查看其它组织成员的审计日志。
  management_event_selector.exclude_service.[N]
    array<string>    标识不转储的云服务名称。
    目前只支持设置为KMS，表示屏蔽KMS服务的createDatakey事件。
  lts.is_lts_enabled
    boolean    是否启用日志服务检索功能。
  lts.log_group_name
    string    云审计服务在日志服务中创建的日志组名称。
  lts.log_topic_name
    string    云审计服务在日志服务中创建的日志主题名称。
  tracker_type
    string    标识追踪器类型。
    目前支持系统追踪器类型有管理类追踪器（system）和数据类追踪器（data）。
  domain_id
    string    账号ID，参见《云审计服务API参考》“获取账号ID和项目ID”章节。
  project_id
    string    项目ID。
  tracker_name
    string    标识追踪器名称，当前版本默认为“system”。
  agency_name
    string    云服务委托名称。
  status
    string    标识追踪器状态，包括正常（enabled），停止（disabled）和异常（error）三种状态，状态为异常时需通过明细（detail）字段说明错误来源。
  detail
    string    该参数仅在追踪器状态异常时返回，用于标识追踪器异常的原因，包括桶策略异常（bucketPolicyError），桶不存在（noBucket）和欠费或冻结（arrears）三种原因。
  is_support_trace_files_encryption
    boolean    事件文件转储加密功能开关。
    该参数必须与kms_id参数同时使用。
    当前环境仅"tracker_type"参数值为"system"时支持该功能。
  obs_info.bucket_name
    string    标识OBS桶名称。由数字或字母开头，支持小写字母、数字、“-”、“.”，长度为3～63个字符。
  obs_info.file_prefix_name
    string    标识需要存储于OBS的日志文件前缀，0-9，a-z，A-Z，'-'，'.'，'_'长度为0～64字符。
  obs_info.is_obs_created
    boolean    标识配置桶是否由追踪器自动创建。
  obs_info.is_authorized_bucket
    boolean    标识配置桶是否已经授权给CTS服务账号。
  obs_info.bucket_lifecycle
    integer    标识配置桶内对象存储周期。
    当"tracker_type"参数值为"data"时该参数值有效。
  obs_info.compress_type
    string    压缩类型。包括不压缩（json），压缩（gzip）两种状态。默认为gzip格式。
  obs_info.is_sort_by_service
    boolean    路径按云服务划分，打开后转储文件路径中将增加云服务名。默认为true。
  data_bucket.data_bucket_name
    string    标识OBS桶名称。由数字或字母开头，支持小写字母、数字、“-”、“.”，长度为3～63个字符。
  data_bucket.search_enabled
    boolean    追踪桶日志是否支持搜索。
  data_bucket.data_event.[N]
    array<string>    数据类追踪器追踪对象的桶名。
    - 当启用或者停用数据类追踪器时，该参数为必选。
    - 管理类追踪器无此参数。
    - 追踪器一旦创建追踪桶无法修改。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "create_time": 1587958482923,
  "domain_id": "aexxxxxxxx4d4fb4bexxxxxxx791fbf",
  "id": "2e6fa9b8-8c6e-456d-b5d3-77be972d220b",
  "is_support_trace_files_encryption": true,
  "kms_id": "13a4207c-7abe-4b68-8510-16b84c3b5504",
  "log_file_validate": {
    "is_support_validate": true
  },
  "lts": {
    "is_lts_enabled": true,
    "log_group_name": "CTS",
    "log_topic_name": "system-trace"
  },
  "obs_info": {
    "bucket_lifecycle": 30,
    "bucket_name": "test-bucket",
    "file_prefix_name": "11",
    "is_authorized_bucket": false,
    "is_obs_created": false
  },
  "project_id": "bb1xxxxxxxxe4f498cbxxxxxxxx35634",
  "status": "enabled",
  "tracker_name": "system",
  "tracker_type": "system"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

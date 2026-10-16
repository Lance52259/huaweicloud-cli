# UpdateTracker

云审计服务支持修改已创建追踪器的配置项，包括OBS桶转储、关键事件通知、事件转储加密、通过LTS对管理类事件进行检索、事件文件完整性校验以及追踪器启停状态等相关参数，修改追踪器对已有的操作记录没有影响。修改追踪器完成后，系统立即以新的规则开始记录操作。

- 云服务：CTS（CTS）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/tracker`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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
    参数值为"cts_admin_trust"时，更新追踪器会自动创建一个云服务委托：cts_admin_trust。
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
  --status
    optional    string    body    标识追踪器状态，该接口中可修改的状态包括正常（enabled）和停止（disabled）。如果选择修改状态为停止，则修改成功后追踪器停止记录事件。
```

## 请求示例

1. 执行 `hcloud CTS UpdateTracker --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CTS UpdateTracker --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "agency_name": "value",
    "data_bucket": {
      "data_bucket_name": "value",
      "data_event": [
        {}
      ]
    },
    "is_lts_enabled": true,
    "is_organization_tracker": true,
    "is_support_trace_files_encryption": true,
    "is_support_validate": true,
    "kms_id": "value",
    "management_event_selector": {
      "exclude_service": [
        {}
      ]
    },
    "obs_info": {
      "bucket_lifecycle": 1,
      "bucket_name": "value",
      "compress_type": "value",
      "file_prefix_name": "value",
      "is_obs_created": true,
      "is_sort_by_service": true
    },
    "status": "value",
    "tracker_name": "value",
    "tracker_type": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CTS UpdateTracker --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

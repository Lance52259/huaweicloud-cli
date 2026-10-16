# ListTrackers

开通云审计服务成功后，您可以在追踪器信息页面查看追踪器的详细信息。详细信息主要包括追踪器名称，用于存储操作事件的OBS桶名称和OBS桶中的事件文件前缀。

- 云服务：CTS（CTS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/trackers`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --tracker_name
    optional    string    query    标示追踪器名称。
    在不传入该字段的情况下，将查询租户所有的追踪器。
  --tracker_type
    optional    string    query    标识追踪器类型。
    目前支持系统追踪器有管理类追踪器（system）和数据类追踪器（data）。
```

## 请求示例

```bash
hcloud CTS ListTrackers --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  trackers.[N].id
    string    追踪器唯一标识。
  trackers.[N].create_time
    integer    追踪器创建时间戳。
  trackers.[N].kms_id
    string    事件文件转储加密所采用的秘钥id（从KMS获取）。
    当"tracker_type"参数值为"system"和"is_support_trace_files_encryption"参数值为“是”时，此参数为必选项。
  trackers.[N].is_support_validate
    boolean    是否打开事件文件校验。
  trackers.[N].is_organization_tracker
    boolean    是否应用到我的组织。
    只针对管理类追踪器。设置为true时，ORG组织下所有成员当前区域的审计日志会转储到该追踪器配置的OBS桶或者LTS日志流，但是事件列表界面不支持查看其它组织成员的审计日志。
  trackers.[N].agency_name
    string    云服务委托名称。
  trackers.[N].management_event_selector.exclude_service.[N]
    array<string>    标识不转储的云服务名称。
    目前只支持设置为KMS，表示屏蔽KMS服务的createDatakey事件。
  trackers.[N].lts.is_lts_enabled
    boolean    是否启用日志服务检索功能。
  trackers.[N].lts.log_group_name
    string    云审计服务在日志服务中创建的日志组名称。
  trackers.[N].lts.log_topic_name
    string    云审计服务在日志服务中创建的日志主题名称。
  trackers.[N].tracker_type
    string    标识追踪器类型。
    目前支持系统追踪器类型有管理类追踪器（system）和数据类追踪器（data）。
  trackers.[N].domain_id
    string    账号ID，参见《云审计服务API参考》“获取账号ID和项目ID”章节。
  trackers.[N].project_id
    string    项目ID。
  trackers.[N].tracker_name
    string    标识追踪器名称，当前版本默认为“system”。
  trackers.[N].status
    string    标识追踪器状态，包括正常（enabled），停止（disabled）和异常（error）三种状态，状态为异常时需通过明细（detail）字段说明错误来源。
  trackers.[N].detail
    string    该参数仅在追踪器状态异常时返回，用于标识追踪器异常的原因，包括桶策略异常（bucketPolicyError），桶不存在（noBucket）和欠费或冻结（arrears）三种原因。
  trackers.[N].is_support_trace_files_encryption
    boolean    事件文件转储加密功能开关。
    该参数必须与kms_id参数同时使用。
    当前环境仅"tracker_type"参数值为"system"时支持该功能。
  trackers.[N].group_id
    string    LTS服务日志组的ID。
  trackers.[N].stream_id
    string    LTS服务日志流的ID。
  trackers.[N].obs_info.bucket_name
    string    标识OBS桶名称。由数字或字母开头，支持小写字母、数字、“-”、“.”，长度为3～63个字符。
  trackers.[N].obs_info.file_prefix_name
    string    标识需要存储于OBS的日志文件前缀，0-9，a-z，A-Z，'-'，'.'，'_'长度为0～64字符。
  trackers.[N].obs_info.is_obs_created
    boolean    标识配置桶是否由追踪器自动创建。
  trackers.[N].obs_info.is_authorized_bucket
    boolean    标识配置桶是否已经授权给CTS服务账号。
  trackers.[N].obs_info.bucket_lifecycle
    integer    标识配置桶内对象存储周期。
    当"tracker_type"参数值为"data"时该参数值有效。
  trackers.[N].obs_info.compress_type
    string    压缩类型。包括不压缩（json），压缩（gzip）两种状态。默认为gzip格式。
  trackers.[N].obs_info.is_sort_by_service
    boolean    路径按云服务划分，打开后转储文件路径中将增加云服务名。默认为true。
  trackers.[N].data_bucket.data_bucket_name
    string    标识OBS桶名称。由数字或字母开头，支持小写字母、数字、“-”、“.”，长度为3～63个字符。
  trackers.[N].data_bucket.search_enabled
    boolean    追踪桶日志是否支持搜索。
  trackers.[N].data_bucket.data_event.[N]
    array<string>    数据类追踪器追踪对象的桶名。
    - 当启用或者停用数据类追踪器时，该参数为必选。
    - 管理类追踪器无此参数。
    - 追踪器一旦创建追踪桶无法修改。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "trackers": [
    {
      "create_time": 1589886034121,
      "domain_id": "2306579dc99f4c8690b14b68e734fcd9",
      "groupId": "26fa12ac-75f7-42ed-8118-ab9f2263042f",
      "id": "ebf8d1c3-762b-4ce3-b316-6b1aa32f8be3",
      "is_support_trace_files_encryption": true,
      "is_support_validate": false,
      "kms_id": "7dbbb3fa-93e4-4528-bc7b-9beb794b0229",
      "lts": {
        "is_lts_enabled": true,
        "log_group_name": "CTS",
        "log_topic_name": "system-trace"
      },
      "obs_info": {
        "bucket_lifecycle": 0,
        "bucket_name": "",
        "file_prefix_name": "",
        "is_authorized_bucket": false,
        "is_obs_created": false
      },
      "project_id": "24edf66e79d04187acb99a463e610764",
      "status": "enabled",
      "streamId": "4a1ef2b6-d79a-4dc6-90f0-48151cd5491b",
      "tracker_name": "system",
      "tracker_type": "system"
    },
    {
      "create_time": 1589276171198,
      "data_bucket": {
        "data_bucket_name": "cstest0423",
        "data_event": [
          "READ",
          "WRITE"
        ],
        "search_enabled": false
      },
      "domain_id": "2306579dc99f4c8690b14b68e734fcd9",
      "id": "c9a3961d-3aa0-4e60-8e63-dd4ce7f1a88a",
      "is_support_trace_files_encryption": false,
      "is_support_validate": false,
      "lts": {
        "is_lts_enabled": false,
        "log_group_name": "CTS",
        "log_topic_name": "sdsa"
      },
      "obs_info": {
        "bucket_lifecycle": 0,
        "bucket_name": "",
        "file_prefix_name": "",
        "is_authorized_bucket": false,
        "is_obs_created": false
      },
      "project_id": "24edf66e79d04187acb99a463e610764",
      "status": "enabled",
      "tracker_name": "sdsa",
      "tracker_type": "data"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

# ShowFlinkSavepoint

获取指定Savepoint的详细信息。此接口为同步接口，响应中包含Savepoint的完整状态和配置信息。
可通过[查询Flink作业Savepoint列表](ListFlinkSavepoint.xml)接口获取Savepoint列表。

- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`GET /v2/workspaces/{{workspace_id}}/flink-jobs/{{job_id}}/flink-savepoints/{{savepoint_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --job_id
    required    string    path    **参数解释**：Flink作业ID，用于唯一标识一个Flink作业，可通过[查询Flink作业列表](ListFlinkJobs.xml)接口获取。
    **约束限制**：不涉及。
    **取值范围**：采用UUIDv7格式，固定36个字符。
    **默认取值**：不涉及。
  --savepoint_id
    required    string    path    **参数解释**：Savepoint唯一标识，用于唯一标识一个Flink快照，可通过[查询Flink作业Savepoint列表](ListFlinkSavepoint.xml)接口获取。
    **约束限制**：不涉及。
    **取值范围**：采用UUIDv7格式，固定36个字符。
    **默认取值**：不涉及。
  --workspace_id
    required    string    path    **参数解释**：工作空间的ID。
    **约束限制**：不涉及。
    **取值范围**：长度为1~36个字符，支持大小写英文字母、数字、连字符。
    **默认取值**：不涉及。
```

## 请求示例

```bash
hcloud AIDataLake ShowFlinkSavepoint --cli-profile=profileName --job_id=value --savepoint_id=value --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "completed_time": 1768444800000,
  "create_user": {
    "user_id": "123",
    "user_name": "testuser01"
  },
  "created_time": 1768444200000,
  "description": "升级前备份。",
  "drain_mode_enabled": false,
  "format": "NATIVE",
  "job_id": "019f609a-e90c-xxxx-xxxx-a4ec9018e7f2",
  "location": "obs://my-flink-bucket/aidatalake/workspace_57fd5733-xxxx-xxxx-85a9-c6e7f39b1891/flink/endpoint_4702a179-xxxx-xxxx-81c3-6cd4d8090671/jobs/savepoint/019f609a-e90c-xxxx-xxxx-a4ec9018e7f2/2026-01-15_10-30-00/savepoint-xxxxxx-4338cc24d240",
  "savepoint_id": "019f68a2-5e11-xxxx-xxxx-6e670d65ab03",
  "status": {
    "state": "COMPLETED"
  },
  "trigger_type": "USER_REQUEST"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

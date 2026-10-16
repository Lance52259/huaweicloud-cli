# ShowFlinkJob

获取Flink作业实例的详细信息。此接口为同步接口，响应中包含作业的完整配置和运行状态信息。
可通过[查询Flink作业事件详情列表](ListFlinkJobEvents.xml)接口获取作业运行事件。

- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`GET /v2/workspaces/{{workspace_id}}/flink-jobs/{{job_id}}`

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
  --workspace_id
    required    string    path    **参数解释**：工作空间的ID。
    **约束限制**：不涉及。
    **取值范围**：长度为1~36个字符，支持大小写英文字母、数字、连字符。
    **默认取值**：不涉及。
```

## 请求示例

```bash
hcloud AIDataLake ShowFlinkJob --cli-profile=profileName --job_id=value --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "client_token": "019f8cc4-1cf2-xxxx-xxxx-bf8634076872",
  "create_time": 1705896000000,
  "create_user": {
    "user_id": "001",
    "user_name": "testuser"
  },
  "description": "测试Flink作业。",
  "end_time": 0,
  "endpoint_id": "4702a179-xxxx-xxxx-81c3-6cd4d8090671",
  "endpoint_name": "test-endpoint",
  "execution_mode": "STREAMING",
  "flink_config": {
    "execution.checkpointing.dir": "obs://my-flink-bucket/aidatalake/workspace_57fd5733-xxxx-xxxx-85a9-c6e7f39b1891/flink/endpoint_4702a179-xxxx-xxxx-81c3-6cd4d8090671/jobs/checkpoint/019f609a-e90c-xxxx-xxxx-a4ec9018e7f2",
    "execution.checkpointing.num-retained": "6",
    "execution.checkpointing.savepoint-dir": "obs://my-flink-bucket/aidatalake/workspace_57fd5733-xxxx-xxxx-85a9-c6e7f39b1891/flink/endpoint_4702a179-xxxx-xxxx-81c3-6cd4d8090671/jobs/savepoint/019f609a-e90c-xxxx-xxxx-a4ec9018e7f2",
    "high-availability.storageDir": "obs://my-flink-bucket/aidatalake/workspace_57fd5733-xxxx-xxxx-85a9-c6e7f39b1891/flink/endpoint_4702a179-xxxx-xxxx-81c3-6cd4d8090671/jobs/ha/019f609a-e90c-xxxx-xxxx-a4ec9018e7f2",
    "taskmanager.numberOfTaskSlots": "1"
  },
  "image_config": {
    "image_id": "de67c4dc-xxxx-xxxx-xxxx-db12828dab7a",
    "image_version_id": "e0ebd72a-xxxx-xxxx-xxxx-1252617297fb",
    "image_version_type": "STABLE",
    "release_version": "AIDataLake.26.9.0(Flink1.20.0,JRE21)"
  },
  "job_agency": "test-agency",
  "job_config": {
    "sql_script_file": "obs://my-flink-bucket/path/to/script.sql",
    "type": "FLINK_SQL_JOB"
  },
  "job_id": "019f609a-e90c-xxxx-xxxx-a4ec9018e7f2",
  "log_url": "obs://my-flink-bucket/aidatalake/workspace_57fd5733-xxxx-xxxx-85a9-c6e7f39b1891/flink/endpoint_4702a179-xxxx-xxxx-81c3-6cd4d8090671/jobs/logs/019f609a-e90c-xxxx-xxxx-a4ec9018e7f2",
  "logging_config": {
    "root_logger_level": "INFO"
  },
  "metric": {
    "total_cpu": 2000,
    "total_disk": 60,
    "total_memory": 8192
  },
  "name": "test-flink-job",
  "obs_bucket_name": "my-flink-bucket",
  "resource_config": {
    "jobmanager_resource_spec": {
      "cpu": 1000,
      "disk": 30,
      "memory": 4096
    },
    "parallelism": 1,
    "taskmanager_resource_spec": {
      "cpu": 1000,
      "disk": 30,
      "memory": 4096
    }
  },
  "restore_strategy": {
    "restore_type": "NONE"
  },
  "start_time": 1705896545546,
  "status": {
    "state": "RUNNING"
  },
  "update_time": 1705896000000,
  "update_user": {
    "user_id": "001",
    "user_name": "testuser"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

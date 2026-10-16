# ShowRayJob

查看Ray作业详情。本接口为同步接口，当前查看Ray作业详情请求下发成功后会返回结果。

- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`GET /v2/workspaces/{{workspace_id}}/ray-jobs/{{job_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --job_id
    required    string    path    **参数解释**：作业ID。
    **约束限制**：不涉及。
    **取值范围**：长度为1~36的字母、数字、中划线的组合。
    **默认取值**：不涉及。
  --workspace_id
    required    string    path    **参数解释**：工作空间的ID。
    **约束限制**：不涉及。
    **取值范围**：长度为1~36个字符，支持大小写英文字母、数字、连字符。
    **默认取值**：不涉及。
```

## 请求示例

```bash
hcloud AIDataLake ShowRayJob --cli-profile=profileName --job_id=value --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "config": {
    "entrypoint": "echo helloworldstart;\\n sleep 100;\\necho helloworldend;\\n",
    "image": {
      "image_id": "2ca95307-9e39-4ab5-a101-7c05486977b4",
      "image_version_id": "8952ce4a-86bb-4f24-95e8-f2091bfa3f49"
    },
    "rayjob_strategy": {
      "queued_timeout": 180,
      "running_timeout": 180
    },
    "resource_config": {
      "head_resource_spec": {
        "cpu": 2000,
        "gpu": 1,
        "memory": 4096,
        "npu": 1
      },
      "worker_resource_spec": [
        {
          "cpu": 2000,
          "enable_autoscaling": true,
          "gpu": 1,
          "memory": 4096,
          "npu": 1,
          "worker_max_replicas": 1,
          "worker_min_replicas": 1,
          "worker_replicas": 1
        }
      ]
    }
  },
  "create_time": "2026-06-27T10:05:24.593+00:00",
  "create_user": {
    "domain_id": "your-domain-id",
    "domain_name": "your_domain_name",
    "user_id": "your-user-id",
    "user_name": "your_user_name"
  },
  "description": "rayjob1",
  "duration": 325,
  "end_time": "2026-06-27T10:10:57.000+00:00",
  "endpoint_name": "ray-cpu-endpoint",
  "error": {
    "error_code": "AIDataLake.00000000",
    "error_msg": "Job finished successfully.",
    "solution_msg": ""
  },
  "federation_name": "ray-abc-federation",
  "history_server_enabled": false,
  "id": "019ef7e8-a783-78aa-bd98-6f56b32786c4",
  "name": "rayjob1",
  "start_time": "2026-06-27T10:05:32.000+00:00",
  "status": "SUCCEEDED",
  "update_time": "2026-06-27T10:10:57.177+00:00"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AIDataLake.01011001",
  "error_msg": "Invalid parameter name",
  "solution_msg": "Please check the input parameters according to the documentation(name for ray job)."
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "AIDataLake.01011003",
  "error_msg": "auth token not exists in header",
  "solution_msg": "Please check if auth token is included in the request header."
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "AIDataLake.01011005",
  "error_msg": "current account has no permission",
  "solution_msg": "Please connect administrators to add permission."
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "AIDataLake.01051001",
  "error_msg": "Ray job does not exist",
  "solution_msg": "Please check if ray job is entered correctly."
}
```
### 错误响应示例（HTTP 408）

```json
{
  "error_code": "common.00000408",
  "error_msg": "timeout exception occurred",
  "solution_msg": "The backend request timed out, check service health and network connectivity, then retry."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "common.00000500",
  "error_msg": "internal error",
  "solution_msg": "Contact operations for analysis."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

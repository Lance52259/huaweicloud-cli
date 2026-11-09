# ListRayJobs

列举所有Ray作业。列举工作空间下的作业，分页返回。本接口为同步接口，当前列举所有Ray作业请求下发后会返回结果。

- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`GET /v2/workspaces/{{workspace_id}}/ray-jobs`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --workspace_id
    required    string    path    **参数解释**：工作空间ID，可通过[获取工作空间ID](aidatalake_02_0044.xml)获取。
    **约束限制**：不涉及。
    **取值范围**：长度为32~36的英文字符、数字和中划线的组合。
    **默认取值**：不涉及。
  --create_time_after
    optional    integer    query    **参数解释**：用于查询创建时间在该时间点之后的作业。unix时间戳，单位：毫秒。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --create_time_before
    optional    integer    query    **参数解释**：用于查询创建时间在该时间点之前的作业。unix时间戳，单位：毫秒。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --endpoint_name
    optional    string    query    **参数解释**：通过端点名称检索的参数。
    **约束限制**：不涉及。
    **取值范围**：长度为1~64的中文、英文字母、数字、下划线、中划线、点号、空格的组合。
    **默认取值**：不涉及。
  --federation_name
    optional    string    query    **参数解释**：该参数用于按联邦名称搜索端点。
    **约束限制**：不涉及。
    **取值范围**：长度为1~64的中文、英文字母、数字、下划线、中划线、点号、空格的组合。
    **默认取值**：不涉及。
  --id
    optional    string    query    **参数解释**：通过作业id检索。
    **约束限制**：不涉及。
    **取值范围**：长度为1~36的英文字符、数字和中划线的组合。
    **默认取值**：不涉及。
  --limit
    optional    integer    query    **参数解释**：指定每一页返回的最大条目数。
    **约束限制**：不涉及。
    **取值范围**：1~100。
    **默认取值**：10。
  --marker
    optional    string    query    **参数解释**：上一页中最后一条记录id，查询第一页时传空值。
    **约束限制**：不涉及。
    **取值范围**：长度为1~36个字符，支持大小写英文字母、数字、连字符。
    **默认取值**：不涉及。
  --name
    optional    string    query    **参数解释**：通过名字搜索作业。
    **约束限制**：不涉及。
    **取值范围**：长度为1~64的中文、字母、数字、下划线、中划线的组合。
    **默认取值**：不涉及。
  --status
    optional    array    query    **参数解释**：状态过滤，支持多种状态查询，默认查询所有。
    **约束限制**：不涉及。
    **取值范围**：可选值有：
      - QUEUED：排队中。
      - PENDING：待处理。
      - RUNNING：运行中。
      - CANCELING：取消中。
      - CANCELED：已取消。
      - FAILED：失败。
      - QUEUED_TIMEOUT：排队超时。
      - RUNNING_TIMEOUT：运行超时。
      - SUCCEEDED：成功。
    **默认取值**：不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AIDataLake ListRayJobs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AIDataLake ListRayJobs --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "workspace_id": "value"
  },
  "query": {
    "create_time_after": 1,
    "create_time_before": 1,
    "endpoint_name": "value",
    "federation_name": "value",
    "id": "value",
    "limit": 1,
    "marker": "value",
    "name": "value",
    "status": [
      "value1"
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AIDataLake ListRayJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  next_marker
    string    **参数解释**：下一页查询marker值，若为空表示当前已是最后一页。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  previous_marker
    string    **参数解释**：返回前一页查询地址，为空则表示是第一页。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  current_count
    integer    **参数解释**：本次查询记录总数。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  jobs.[N]
    array<string>    **参数解释**：作业详情信息。
    **约束限制**：不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "current_count": 1,
  "jobs": [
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
  ],
  "next_marker": "",
  "previous_marker": ""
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
  "error_code": "AIDataLake.00090009",
  "error_msg": "The resource not exists.",
  "solution_msg": "Please try to use correct info."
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

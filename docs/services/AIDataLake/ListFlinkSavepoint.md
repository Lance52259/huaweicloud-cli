# ListFlinkSavepoint

查询指定Flink作业的Savepoint记录，返回分页列表。此接口为同步接口，响应中包含Savepoint的详细信息。
可通过[查询Flink作业Savepoint详情](ShowFlinkSavepoint.xml)接口获取指定Savepoint的详细信息。

- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`GET /v2/workspaces/{{workspace_id}}/flink-jobs/{{job_id}}/flink-savepoints`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --job_id
    required    string    path    **参数解释**：Flink作业ID，用于唯一标识一个Flink作业，可通过[查询Flink作业列表](ListFlinkJobs.xml)接口获取。
    **约束限制**：不涉及。
    **取值范围**：采用UUIDv7格式，固定36个字符。
    **默认取值**：不涉及。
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
  --limit
    optional    integer    query    **参数解释**：指定每一页返回的最大条目数。
    **约束限制**：不涉及。
    **取值范围**：1~100。
    **默认取值**：10。
  --offset
    optional    integer    query    **参数解释**：偏移量，表示从此偏移量开始查询。
    **约束限制**：不涉及。
    **取值范围**：0~1000000000。
    **默认取值**：0。
  --state
    optional    string    query    **参数解释**：Savepoint状态，用于按状态筛选Savepoint列表。
    **约束限制**：不涉及。
    **取值范围**：
      - TRIGGER_PENDING：排队等待执行。
      - IN_PROGRESS：执行中。
      - COMPLETED：触发成功。
      - FAILED：触发失败。
      - ABANDONED：放弃/失效。
    **默认取值**：不涉及。
  --trigger_type
    optional    string    query    **参数解释**：Savepoint触发类型，用于按触发类型筛选Savepoint列表。
    **约束限制**：不涉及。
    **取值范围**：固定值USER_REQUEST，表示由用户手动生成。
    **默认取值**：不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AIDataLake ListFlinkSavepoint --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AIDataLake ListFlinkSavepoint --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "job_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "create_time_after": 1,
    "create_time_before": 1,
    "limit": 1,
    "offset": 1,
    "state": "value",
    "trigger_type": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AIDataLake ListFlinkSavepoint --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    **参数解释**：Savepoint总数。
    **取值范围**：0~2147483647。
  savepoints.[N].savepoint_id
    string    **参数解释**：Savepoint唯一标识。
    **取值范围**：UUIDv7格式，固定36位，由英文小写字母、数字及中划线组成。
  savepoints.[N].job_id
    string    **参数解释**：关联的Flink作业ID。
    **取值范围**：UUIDv7格式，固定36位，由英文小写字母、数字及中划线组成。
  savepoints.[N].trigger_type
    string    **参数解释**：Savepoint触发类型。
    **取值范围**：固定值USER_REQUEST，表示由用户手动生成。
  savepoints.[N].trigger_type
    string    **参数解释**：Savepoint触发类型枚举。
    **取值范围**：固定值USER_REQUEST，表示由用户手动生成。
  savepoints.[N].status
    string    **参数解释**：Savepoint的状态信息。
  savepoints.[N].status.state
    string    **参数解释**：Savepoint当前状态。
    **取值范围**：
      - TRIGGER_PENDING：排队等待执行。
      - IN_PROGRESS：执行中。
      - COMPLETED：触发成功。
      - FAILED：触发失败。
      - ABANDONED：放弃/失效。
  savepoints.[N].status.state
    string    **参数解释**：Savepoint状态枚举。
    **约束限制**：不涉及。
    **取值范围**：
      - TRIGGER_PENDING：排队等待执行。
      - IN_PROGRESS：执行中。
      - COMPLETED：触发成功。
      - FAILED：触发失败。
      - ABANDONED：放弃/失效。
    **默认取值**：不涉及。
  savepoints.[N].status.state_message
    string    **参数解释**：状态消息详情。
    **取值范围**：0~512个字符。
  savepoints.[N].created_time
    integer    **参数解释**：创建时间戳。
    **取值范围**：0~4102416000000，13位毫秒时间戳。
  savepoints.[N].location
    string    **参数解释**：快照存储路径。
    **取值范围**：1~512个字符，需以obs://开头。
  savepoints.[N].description
    string    **参数解释**：作业快照描述。
    **取值范围**：0~512个字符。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "savepoints": [
    {
      "created_time": 1768444200000,
      "description": "升级前备份。",
      "job_id": "019f609a-e90c-xxxx-xxxx-a4ec9018e7f2",
      "location": "obs://my-flink-bucket/aidatalake/workspace_57fd5733-xxxx-xxxx-85a9-c6e7f39b1891/flink/endpoint_4702a179-xxxx-xxxx-81c3-6cd4d8090671/jobs/savepoint/019f609a-e90c-xxxx-xxxx-a4ec9018e7f2/2026-01-15_10-30-00/savepoint-2bf36d-c160c7d530c8",
      "savepoint_id": "019f68a2-5e11-xxxx-xxxx-6e670d65ab03",
      "status": {
        "state": "COMPLETED"
      },
      "trigger_type": "USER_REQUEST"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AIDataLake.01011001",
  "error_msg": "Invalid parameter",
  "solution_msg": "Please check the input parameters according to the documentation."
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
  "error_msg": "Flink job 019f609a-e90c-xxxx-xxxx-a4ec9018e7f2 does not exist",
  "solution_msg": "Please check if Flink job 019f609a-e90c-xxxx-xxxx-a4ec9018e7f2 is entered correctly or has been deleted."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "AIDataLake.01010001",
  "error_msg": "Internal system error",
  "solution_msg": "Contact operations for analysis."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

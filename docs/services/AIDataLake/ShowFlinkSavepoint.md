# ShowFlinkSavepoint

获取指定Savepoint的详细信息。此接口为同步接口，响应中包含Savepoint的完整状态和配置信息。
可通过[查询Flink作业Savepoint列表](ListFlinkSavepoint.xml)接口获取Savepoint列表。

- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`GET /v2/workspaces/{{workspace_id}}/flink-jobs/{{job_id}}/flink-savepoints/{{savepoint_id}}`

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
  --savepoint_id
    required    string    path    **参数解释**：Savepoint唯一标识，用于唯一标识一个Flink快照，可通过[查询Flink作业Savepoint列表](ListFlinkSavepoint.xml)接口获取。
    **约束限制**：不涉及。
    **取值范围**：采用UUIDv7格式，固定36个字符。
    **默认取值**：不涉及。
  --workspace_id
    required    string    path    **参数解释**：工作空间ID，可通过[获取工作空间ID](aidatalake_02_0044.xml)获取。
    **约束限制**：不涉及。
    **取值范围**：长度为32~36的英文字符、数字和中划线的组合。
    **默认取值**：不涉及。
```

## 请求示例

```bash
hcloud AIDataLake ShowFlinkSavepoint --cli-profile=profileName --job_id=value --savepoint_id=value --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  savepoint_id
    string    **参数解释**：Savepoint唯一标识。
    **取值范围**：UUIDv7格式，固定36位，由英文小写字母、数字及中划线组成。
  job_id
    string    **参数解释**：关联的Flink作业ID。
    **取值范围**：UUIDv7格式，固定36位，由英文小写字母、数字及中划线组成。
  trigger_type
    string    **参数解释**：Savepoint触发类型。
    **取值范围**：固定值USER_REQUEST，表示由用户手动生成。
  trigger_type
    string    **参数解释**：Savepoint触发类型枚举。
    **取值范围**：固定值USER_REQUEST，表示由用户手动生成。
  format
    string    **参数解释**：Savepoint存储格式。
    **取值范围**：
      - NATIVE：原生格式。
      - CANONICAL：通用格式。
  format
    string    **参数解释**：Savepoint格式类型。
    **约束限制**：不涉及。
    **取值范围**：
      - NATIVE：原生格式。
      - CANONICAL：通用格式。
    **默认取值**：NATIVE。
  status
    string    **参数解释**：Savepoint的状态信息。
  status.state
    string    **参数解释**：Savepoint当前状态。
    **取值范围**：
      - TRIGGER_PENDING：排队等待执行。
      - IN_PROGRESS：执行中。
      - COMPLETED：触发成功。
      - FAILED：触发失败。
      - ABANDONED：放弃/失效。
  status.state
    string    **参数解释**：Savepoint状态枚举。
    **约束限制**：不涉及。
    **取值范围**：
      - TRIGGER_PENDING：排队等待执行。
      - IN_PROGRESS：执行中。
      - COMPLETED：触发成功。
      - FAILED：触发失败。
      - ABANDONED：放弃/失效。
    **默认取值**：不涉及。
  status.state_message
    string    **参数解释**：状态消息详情。
    **取值范围**：0~512个字符。
  drain_mode_enabled
    boolean    **参数解释**：是否启用了Drain模式。启用后，触发Savepoint前将先发送Watermark到所有算子以触发窗口计算完成，然后再保存状态快照。
    **取值范围**：
      - true：已启用Drain模式。
      - false：未启用Drain模式。
  location
    string    **参数解释**：Savepoint存储路径。
    **取值范围**：1~512个字符，需以obs://开头。
  created_time
    integer    **参数解释**：创建时间戳。
    **取值范围**：0~4102416000000，13位毫秒时间戳。
  completed_time
    integer    **参数解释**：完成时间戳。
    **取值范围**：0~4102416000000，13位毫秒时间戳。
  create_user
    string    **参数解释**：作业快照创建者信息。
  create_user.user_id
    string    **参数解释**：创建者用户ID，用于标识作业的创建者。
    **取值范围**：长度为1~128个字符，只能由英文字母和数字组成。
  create_user.user_name
    string    **参数解释**：创建者用户名称，用于显示作业的创建者名称。
    **取值范围**：长度为0~128个字符。
  description
    string    **参数解释**：作业快照描述。
    **取值范围**：0~512个字符。
```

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
  "error_code": "AIDataLake.01051101",
  "error_msg": "Flink savepoint 019f68a2-5e11-xxxx-xxxx-6e670d65ab03 does not exist",
  "solution_msg": "Please check if Flink savepoint 019f68a2-5e11-xxxx-xxxx-6e670d65ab03 is entered correctly or has been deleted"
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

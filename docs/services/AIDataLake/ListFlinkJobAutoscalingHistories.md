# ListFlinkJobAutoscalingHistories

查询Flink作业自动调优历史记录，包含每次扩缩容操作的详细信息。此接口为同步接口，支持分页查询。

- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`GET /v2/workspaces/{{workspace_id}}/flink-jobs/{{job_id}}/autoscaling-histories`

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
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AIDataLake ListFlinkJobAutoscalingHistories --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AIDataLake ListFlinkJobAutoscalingHistories --skeleton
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
    "limit": 1,
    "offset": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AIDataLake ListFlinkJobAutoscalingHistories --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  autoscaling_histories.[N].tuning_id
    string    **参数解释**：调优记录唯一ID。
    **取值范围**：UUID格式，长度为36个字符。
  autoscaling_histories.[N].job_id
    string    **参数解释**：Flink作业ID。
    **取值范围**：UUIDv7格式，长度为36个字符。
  autoscaling_histories.[N].action_type
    string    **参数解释**：调优动作类型。
    **取值范围**：
      - SCALE_OUT：扩容（并行度增加）。
      - SCALE_IN：缩容（并行度减少）。
  autoscaling_histories.[N].tuning_message
    string    **参数解释**：调优消息，国际化字符串，人类可读，不建议程序化解析。
    **取值范围**：不涉及。
  autoscaling_histories.[N].old_resource_setting.parallelism.{*}
    integer    **参数解释**：变更前各算子的并行度，key为算子ID，value为并行度。
    **取值范围**：不涉及。
  autoscaling_histories.[N].new_resource_setting.parallelism.{*}
    integer    **参数解释**：变更后各算子的并行度，key为算子ID，value为并行度。
    **取值范围**：不涉及。
  autoscaling_histories.[N].trigger_time
    string    **参数解释**：调优触发时间，格式为ISO 8601标准的UTC日期时间字符串。
    **取值范围**：不涉及。
  count
    integer    **参数解释**：调优历史记录总数。
    **取值范围**：不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "autoscaling_histories": [
    {
      "action_type": "SCALE_OUT",
      "job_id": "01a038e4-4be8-xxxx-xxxx-c306ca6d2ade",
      "new_resource_setting": {
        "parallelism": {
          "filter": 4,
          "source": 4
        }
      },
      "old_resource_setting": {
        "parallelism": {
          "filter": 2,
          "source": 2
        }
      },
      "trigger_time": "2026-08-25T10:30:00.000+00:00",
      "tuning_id": "a1b2c3d4-e5f6-xxxx-xxxx-ef1234567890",
      "tuning_message": "dae3eb9dfe017c04da35c041f0e70581并行度从2扩容至4"
    }
  ],
  "count": 15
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

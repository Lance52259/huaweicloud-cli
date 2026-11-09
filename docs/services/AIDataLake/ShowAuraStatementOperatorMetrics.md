# ShowAuraStatementOperatorMetrics

查看SQL执行算子监控记录。 用户可通过该接口查看SQL执行算子监控记录，输入为SQL Session id、statement id，返回操作结果。 此接口为同步接口，无配套使用接口和特殊场景。

- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`GET /v2/workspaces/{{workspace_id}}/aura-sessions/{{session_id}}/statements/{{statement_id}}/operator-metrics`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --session_id
    required    string    path    **参数解释**：会话ID。
    **约束限制**：不涉及。
    **取值范围**：长度为1~36个字符，支持大小写英文字母、数字、连字符。
    **默认取值**：不涉及。
  --statement_id
    required    string    path    **参数解释**：statement id。
    **约束限制**：不涉及。
    **取值范围**：长度为1~36个字符，支持大小写英文字母、数字、下划线。
    **默认取值**：不涉及。
  --workspace_id
    required    string    path    **参数解释**：工作空间ID，可通过[获取工作空间ID](aidatalake_02_0044.xml)获取。
    **约束限制**：不涉及。
    **取值范围**：长度为32~36的英文字符、数字和中划线的组合。
    **默认取值**：不涉及。
```

## 请求示例

```bash
hcloud AIDataLake ShowAuraStatementOperatorMetrics --cli-profile=profileName --session_id=value --statement_id=value --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].session_id
    string    **参数解释**：会话id。
    **取值范围**：长度为1~36个字符，支持大小写英文字母、数字、连字符。
  [N].statement_id
    string    **参数解释**：语句id。
    **取值范围**：长度为1~36个字符，支持大小写英文字母、数字、连字符。
  [N].endpoint_id
    string    **参数解释**：端点id。
    **取值范围**：长度为1~36个字符，支持大小写英文字母、数字、连字符。
  [N].operator_metrics.[N].query_id
    integer    **参数解释**：查询ID。
    **取值范围**：1~9223372036854775807。
  [N].operator_metrics.[N].plan_node_id
    integer    **参数解释**：节点ID。
    **取值范围**：1~2147483647。
  [N].operator_metrics.[N].plan_node_name
    string    **参数解释**：节点名称。
    **取值范围**：长度为1~64个字符，支持大小写英文字母、数字、连字符。
  [N].operator_metrics.[N].start_time
    string    **参数解释**：开始时间，格式为：YYYY-MM-DD HH:MM:SS。
    **取值范围**：时间范围：1000-01-01 00:00:00/9999-12-31 23:59:59。
  [N].operator_metrics.[N].duration
    integer    **参数解释**：执行时长。
    **取值范围**：1~9223372036854775807。
  [N].operator_metrics.[N].status
    string    **参数解释**：算子当前执行状态。
    **取值范围**：
      - init：初始化。
      - waiting：等待中。
      - finished：已结束。
      - running：运行中。
  [N].operator_metrics.[N].query_dop
    integer    **参数解释**：查询的并行度。
    **取值范围**：1~2147483647。
  [N].operator_metrics.[N].estimated_rows
    integer    **参数解释**：预估的行数。
    **取值范围**：1~9223372036854775807。
  [N].operator_metrics.[N].tuple_processed
    integer    **参数解释**：当前已经处理完成的行数。
    **取值范围**：1~9223372036854775807。
  [N].operator_metrics.[N].min_peak_memory
    integer    **参数解释**：内存使用的最小峰值。
    **取值范围**：1~2147483647。
  [N].operator_metrics.[N].max_peak_memory
    integer    **参数解释**：内存使用的最大峰值。
    **取值范围**：1~2147483647。
  [N].operator_metrics.[N].average_peak_memory
    integer    **参数解释**：内存使用的平均峰值。
    **取值范围**：1~2147483647。
  [N].operator_metrics.[N].memory_skew_percent
    integer    **参数解释**：内存使用倾斜百分比。
    **取值范围**：1~2147483647。
  [N].operator_metrics.[N].min_spill_size
    integer    **参数解释**：下盘的最小数据量。
    **取值范围**：1~2147483647。
  [N].operator_metrics.[N].max_spill_size
    integer    **参数解释**：下盘的最大数据量。
    **取值范围**：1~2147483647。
  [N].operator_metrics.[N].average_spill_size
    integer    **参数解释**：下盘的平均数据量。
    **取值范围**：1~2147483647。
  [N].operator_metrics.[N].spill_skew_percent
    string    **参数解释**：下盘数据的倾斜百分比。
    **取值范围**：不涉及。
  [N].operator_metrics.[N].loops
    integer    **参数解释**：算子执行迭代次数。
    **取值范围**：1~2147483647。
  [N].operator_metrics.[N].progress
    string    **参数解释**：执行进度百分比。
    **取值范围**：不涉及。
  [N].operator_metrics.[N].total_read_size
    integer    **参数解释**：所有节点读取的总数据量。
    **取值范围**：1~9223372036854775807。
  [N].operator_metrics.[N].total_write_size
    integer    **参数解释**：所有节点写入的总数据量。
    **取值范围**：1~9223372036854775807。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "operator_metrics": [
    {
      "average_peak_memory": 0,
      "average_spill_size": 0,
      "duration": 20032,
      "estimated_rows": 1,
      "loops": 0,
      "max_peak_memory": 0,
      "max_spill_size": 0,
      "memory_skew_percent": 0,
      "min_peak_memory": 0,
      "min_spill_size": 0,
      "plan_node_id": 1,
      "plan_node_name": "Row Adapter",
      "progress": "0.00%",
      "query_dop": 1,
      "query_id": 132011764077297660,
      "spill_skew_percent": "0%",
      "start_time": "2026-06-15T12:44:06.755+00:00",
      "status": "running",
      "sub_operator_metrics": [
        {
          "average_peak_memory": 0,
          "average_spill_size": 0,
          "duration": 20032,
          "estimated_rows": 1,
          "loops": 0,
          "max_peak_memory": 0,
          "max_spill_size": 0,
          "memory_skew_percent": 0,
          "min_peak_memory": 0,
          "min_spill_size": 0,
          "plan_node_id": 2,
          "plan_node_name": "Vector Result",
          "progress": "0.00%",
          "query_dop": 1,
          "query_id": 132011764077297660,
          "spill_skew_percent": "0%",
          "start_time": "‘2026-06-15T12:44:06.755+00:00'",
          "status": "running",
          "sub_operator_metrics": [],
          "total_read_size": 0,
          "total_write_size": 0,
          "tuple_processed": 0
        }
      ],
      "total_read_size": 0,
      "total_write_size": 0,
      "tuple_processed": 0
    }
  ],
  "session_id": "019ecb4f-0662-7689-b348-a02a5a823a44,",
  "statement_id": "019ecb4f-84b8-7f34-8475-3554291ff8ee,"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AIDataLake.00092031",
  "error_msg": "Invalid parameter name",
  "solution_msg": "Please enter parameters in the correct format."
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "APIG.1002",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "AIDataLake.00090030",
  "error_msg": "Unauthorized requests.",
  "solution_msg": "Check permissions and retry after authorization."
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
  "error_msg": "timeout exception occurred"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "common.00000500",
  "error_msg": "internal error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

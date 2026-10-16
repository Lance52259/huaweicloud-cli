# ShowAuraStatementOperatorMetrics

查看SQL执行算子监控记录。 用户可通过该接口查看SQL执行算子监控记录，输入为SQL Session id、statement id，返回操作结果。 此接口为同步接口，无配套使用接口和特殊场景。

- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`GET /v2/workspaces/{{workspace_id}}/aura-sessions/{{session_id}}/statements/{{statement_id}}/operator-metrics`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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
    required    string    path    **参数解释**：工作空间的ID。
    **约束限制**：不涉及。
    **取值范围**：长度为1~36个字符，支持大小写英文字母、数字、连字符。
    **默认取值**：不涉及。
```

## 请求示例

```bash
hcloud AIDataLake ShowAuraStatementOperatorMetrics --cli-profile=profileName --session_id=value --statement_id=value --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

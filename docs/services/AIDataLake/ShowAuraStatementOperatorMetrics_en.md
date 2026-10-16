# ShowAuraStatementOperatorMetrics

Show SQL Statement Operator Metrics.  Users can view through this API SQL Statement Operator metrics, input is SQL Session id, statement ID, returns the operation result. This API is synchronous, with no companion API or special scenarios.

- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `GET /v2/workspaces/{{workspace_id}}/aura-sessions/{{session_id}}/statements/{{statement_id}}/operator-metrics`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --session_id
    required    string    path    **Parameter Description**: Session ID.
    **Constraints**: N/A.
    **Value Range**: Length is 1-36 characters, supports uppercase and lowercase English letters, numbers, and hyphens.
    **Default Value**: N/A.
  --statement_id
    required    string    path    **Parameter Description**: statement id.
    **Constraints**: N/A.
    **Value Range**: Length is 1-36 characters, supports uppercase and lowercase English letters, numbers, underscores.
    **Default Value**: N/A.
  --workspace_id
    required    string    path    **Parameter Description**: Workspace ID.
    **Constraints**: N/A.
    **Value Range**: Length is 1-36 characters, supports uppercase and lowercase English letters, numbers, and hyphens.
    **Default Value**: N/A.
```

## Examples

```bash
hcloud AIDataLake ShowAuraStatementOperatorMetrics --cli-profile=profileName --session_id=value --statement_id=value --workspace_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

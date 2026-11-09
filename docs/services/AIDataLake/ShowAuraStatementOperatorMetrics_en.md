# ShowAuraStatementOperatorMetrics

Show SQL Statement Operator Metrics。 Users can view through this API SQL Statement Operator metrics, input is SQL Session id、statement ID, returns the operation result. This API is synchronous, with no companion API or special scenarios.

- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `GET /v2/workspaces/{{workspace_id}}/aura-sessions/{{session_id}}/statements/{{statement_id}}/operator-metrics`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --session_id
    required    string    path    **Parameter Description**: Session ID.
    **Constraints**: N/A.
    **Value Range**: Length is 1-36 characters, supports uppercase and lowercase English letters, numbers, and hyphens.
    **Default Value**: N/A.
  --statement_id
    required    string    path    **Parameter Description**: statement id。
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

## Output

Successful response (HTTP 200) fields:

```text
  [N].session_id
    string    **Parameter Description**: Session ID.
    **Value Range**: Length is 1-36 characters, supports uppercase and lowercase English letters, numbers, and hyphens.
  [N].statement_id
    string    **Parameter Description**: Statement ID.
    **Value Range**: Length is 1-36 characters, supports uppercase and lowercase English letters, numbers, and hyphens.
  [N].endpoint_id
    string    **Parameter Description**: Endpoint ID.
    **Value Range**: Length is 1-36 characters, supports uppercase and lowercase English letters, numbers, and hyphens.
  [N].operator_metrics.[N].query_id
    integer    **Parameter Description**: Query ID.
    **Value Range**: 1~9223372036854775807。
  [N].operator_metrics.[N].plan_node_id
    integer    **Parameter Description**: Node ID.
    **Value Range**: 1~2147483647。
  [N].operator_metrics.[N].plan_node_name
    string    **Parameter Description**: Node name.
    **Value Range**: Length is 1-64 characters, supports uppercase and lowercase English letters, numbers, and hyphens.
  [N].operator_metrics.[N].start_time
    string    **Parameter Description**: Start time, format: YYYY-MM-DD HH:MM:SS。
    **Value Range**: Time range: 1000-01-01 00:00:00/9999-12-31 23:59:59。
  [N].operator_metrics.[N].duration
    integer    **Parameter Description**: Execution duration.
    **Value Range**: 1~9223372036854775807。
  [N].operator_metrics.[N].status
    string    **Parameter Description**: Operator current execution status.
    **Value Range**: 
      - init: Initializing.
      - waiting: Waiting.
      - finished: Finished.
      - running: Running.
  [N].operator_metrics.[N].query_dop
    integer    **Parameter Description**: Query parallelism.
    **Value Range**: 1~2147483647。
  [N].operator_metrics.[N].estimated_rows
    integer    **Parameter Description**: Estimated row count.
    **Value Range**: 1~9223372036854775807。
  [N].operator_metrics.[N].tuple_processed
    integer    **Parameter Description**: Number of rows currently processed.
    **Value Range**: 1~9223372036854775807。
  [N].operator_metrics.[N].min_peak_memory
    integer    **Parameter Description**: Minimum memory usage peak.
    **Value Range**: 1~2147483647。
  [N].operator_metrics.[N].max_peak_memory
    integer    **Parameter Description**: Maximum memory usage peak.
    **Value Range**: 1~2147483647。
  [N].operator_metrics.[N].average_peak_memory
    integer    **Parameter Description**: Average memory usage peak.
    **Value Range**: 1~2147483647。
  [N].operator_metrics.[N].memory_skew_percent
    integer    **Parameter Description**: Memory usage skew percentage.
    **Value Range**: 1~2147483647。
  [N].operator_metrics.[N].min_spill_size
    integer    **Parameter Description**: Minimum spill data volume.
    **Value Range**: 1~2147483647。
  [N].operator_metrics.[N].max_spill_size
    integer    **Parameter Description**: Maximum spill data volume.
    **Value Range**: 1~2147483647。
  [N].operator_metrics.[N].average_spill_size
    integer    **Parameter Description**: Average spill data volume.
    **Value Range**: 1~2147483647。
  [N].operator_metrics.[N].spill_skew_percent
    string    **Parameter Description**: Spill data skew percentage.
    **Value Range**: N/A.
  [N].operator_metrics.[N].loops
    integer    **Parameter Description**: Operator execution iteration count.
    **Value Range**: 1~2147483647。
  [N].operator_metrics.[N].progress
    string    **Parameter Description**: Execution progress percentage.
    **Value Range**: N/A.
  [N].operator_metrics.[N].total_read_size
    integer    **Parameter Description**: Total data read by all nodes.
    **Value Range**: 1~9223372036854775807。
  [N].operator_metrics.[N].total_write_size
    integer    **Parameter Description**: Total data written by all nodes.
    **Value Range**: 1~9223372036854775807。
```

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
### Error response example (HTTP 400)

```json
{
  "error_code": "AIDataLake.00092031",
  "error_msg": "Invalid parameter name",
  "solution_msg": "Please enter parameters in the correct format."
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "APIG.1002",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "AIDataLake.00090030",
  "error_msg": "Unauthorized requests.",
  "solution_msg": "Check permissions and retry after authorization."
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "AIDataLake.00090009",
  "error_msg": "The resource not exists.",
  "solution_msg": "Please try to use correct info."
}
```
### Error response example (HTTP 408)

```json
{
  "error_code": "common.00000408",
  "error_msg": "timeout exception occurred"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "common.00000500",
  "error_msg": "internal error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# ShowSparkSqlState

Show SparkSql Job State，This API is synchronous. Can be obtained through List SparkSql jobs API to get statement_ID, returns the job's current status directly after successful call.


- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `GET /v2/workspaces/{{workspace_id}}/spark-sqls/{{statement_id}}/state`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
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
hcloud AIDataLake ShowSparkSqlState --cli-profile=profileName --statement_id=value --workspace_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  statement_id
    string    **Parameter Description**: ID of the SparkSql job, used to uniquely identify a SparkSql job execution.
    **Value Range**: Uses UUID format, length is 36 characters, e.g.: 6c98db52-cac2-4ff1-9a91-b7793e95557d.
  state
    string    **Parameter Description**: SparkSql job execution status.
    **Value Range**: 
      - QUEUED：Queued.
      - RUNNING: Running.
      - CANCELING: Cancelling.
      - CANCELED: Cancelled.
      - FAILED: Execution failed.
      - QUEUED_TIMEOUT: Queue timeout.
      - RUNNING_TIMEOUT: Execution timeout.
      - SUCCEED: Execution succeeded.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "state": "RUNNING",
  "statement_id": "6c98db52-cac2-4ff1-9a91-b7793e95557d"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "AIDataLake.01011001",
  "error_msg": "Invalid parameter statement",
  "solution_msg": "Please check the input parameters according to the documentation(statement for spark sql)."
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "AIDataLake.01011003",
  "error_msg": "auth token not exists in header",
  "solution_msg": "Please check if auth token is included in the request header."
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "AIDataLake.01011005",
  "error_msg": "current account has no permission",
  "solution_msg": "Please connect administrators to add permission."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

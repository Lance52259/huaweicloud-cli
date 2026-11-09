# ShowSparkJobState

Show Spark Job State，This API is synchronous. Can query by job ID Spark job's current execution status, including queued, running, succeeded, failed, etc. Returns the job's current status immediately after calling.

- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `GET /v2/workspaces/{{workspace_id}}/spark-jobs/{{job_id}}/state`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --job_id
    required    string    path    **Parameter Description**: Spark Job ID, used to uniquely identify the job.
    **Constraints**: N/A.
    **Value Range**: Can only consist of English letters, numbers, underscores and hyphens, with length is 1-64 characters.
    **Default Value**: N/A.
  --workspace_id
    required    string    path    **Parameter Description**: Workspace ID.
    **Constraints**: N/A.
    **Value Range**: Length is 1-36 characters, supports uppercase and lowercase English letters, numbers, and hyphens.
    **Default Value**: N/A.
```

## Examples

```bash
hcloud AIDataLake ShowSparkJobState --cli-profile=profileName --job_id=value --workspace_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    **Parameter Description**: Spark Job ID, used to uniquely identify a Spark job.
    **Value Range**: Uses UUID format, length is 36 characters, e.g.: 6c98db52-cac2-4ff1-9a91-b7793e95557d.
  state
    string    **Parameter Description**: Spark job status.
    **Value Range**: 
    - QUEUED：Queued.
    - PENDING: Starting.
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
  "job_id": "6c98db52-cac2-4ff1-9a91-b7793e95557d",
  "state": "RUNNING"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "AIDataLake.01011001",
  "error_msg": "Invalid parameter name",
  "solution_msg": "Please check the input parameters according to the documentation(name for spark job)."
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

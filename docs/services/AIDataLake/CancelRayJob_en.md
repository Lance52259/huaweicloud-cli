# CancelRayJob

Cancel Job. Mainly used for canceling running Ray Job scenarios. This API is asynchronous. After canceling Job request returns job_ID, at this point the cancellation Job is not immediately complete, need to call[Show Ray Job Details](ShowRayJob.xml) to query job status, when job status is CANCELED, the cancellation Job succeeded.

- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `POST /v2/workspaces/{{workspace_id}}/ray-jobs/{{job_id}}/cancel`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --job_id
    required    string    path    **Parameter Description**: Job ID.
    **Constraints**: N/A.
    **Value Range**: Length is 1-36 characters, combination of letters, numbers and hyphens.
    **Default Value**: N/A.
  --workspace_id
    required    string    path    **Parameter Description**: Workspace ID.
    **Constraints**: N/A.
    **Value Range**: Length is 1-36 characters, supports uppercase and lowercase English letters, numbers, and hyphens.
    **Default Value**: N/A.
```

## Examples

```bash
hcloud AIDataLake CancelRayJob --cli-profile=profileName --job_id=value --workspace_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  job_id
    string    **Parameter Description**: Job ID.
    **Value Range**: Length is 1-36 characters, combination of English letters, numbers and hyphens.
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "job_id": "ac8111bf-3601-4905-8ddd-b41d3e636a4e"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "AIDataLake.01011001",
  "error_msg": "Invalid parameter name",
  "solution_msg": "Please check the input parameters according to the documentation(name for ray job)."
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
### Error response example (HTTP 404)

```json
{
  "error_code": "AIDataLake.01051001",
  "error_msg": "Ray job does not exist",
  "solution_msg": "Please check if ray job is entered correctly."
}
```
### Error response example (HTTP 408)

```json
{
  "error_code": "common.00000408",
  "error_msg": "timeout exception occurred",
  "solution_msg": "The backend request timed out, check service health and network connectivity, then retry."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "common.00000500",
  "error_msg": "internal error",
  "solution_msg": "Contact operations for analysis."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

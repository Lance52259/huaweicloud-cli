# DeleteFlinkJob

This API is used to delete a job in any status.

- Service: DLI (DLI)
- API Version: v1
- Request: `DELETE /v1.0/{{project_id}}/streaming/jobs/{{job_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --job_id
    required    integer    path    Job ID.
```

## Examples

```bash
hcloud DLI DeleteFlinkJob --cli-profile=profileName --project_id=value --job_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  is_success
    string    Whether the request is executed. Value true indicates that the request is successfully executed.
  message
    string    System prompt. If execution succeeds, the message may be left blank.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_success": "true",
  "message": "Job deleted."
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLI.17001",
  "error_msg": "The job ID does not exist. Provide an available job ID, which can be obtained from the DLI job list."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

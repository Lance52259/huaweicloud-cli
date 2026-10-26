# RunActionsOnWorkspaceJob

Retries a failed task. Currently, only registration and deregistration tasks can be retried.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/workspace-jobs/{{job_id}}/actions`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --job_id
    required    string    path    Task ID.
  --op_type
    required    string    body    Operation type. **retry**: retrying
```

## Examples

```bash
hcloud Workspace RunActionsOnWorkspaceJob --cli-profile=profileName --project_id=value --job_id=value --op_type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    Task ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "0e2dae94-23ff-449a-bb9c-1b808cf2106d"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

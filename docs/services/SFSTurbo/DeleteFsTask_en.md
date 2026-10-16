# DeleteFsTask

If the asynchronous task is being executed, this API is used to cancel and then delete the task. Otherwise, this API is used to delete the task. Only tasks for querying directory usage can be deleted. Such tasks are also referred to as DU tasks. The value of **feature** in the API request path is **dir-usage**.

- Service: SFSTurbo (SFSTurbo)
- API Version: v1
- Request: `DELETE /v1/{{project_id}}/sfs-turbo/shares/{{share_id}}/fs/{{feature}}/tasks/{{task_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --feature
    required    string    path    Task type. For example, the value for DU tasks is **dir-usage**.
  --share_id
    required    string    path    File system ID
  --task_id
    required    string    path    Task ID
```

## Examples

```bash
hcloud SFSTurbo DeleteFsTask --cli-profile=profileName --project_id=value --feature=value --share_id=value --task_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Error response example (HTTP 400)

```json
{
  "errCode": "SFS.TURBO.0123",
  "errMsg": "feature invalid"
}
```
### Error response example (HTTP 404)

```json
{
  "errCode": "SFS.TURBO.0124",
  "errMsg": "task_id not found"
}
```
### Error response example (HTTP 500)

```json
{
  "errCode": "SFS.TURBO.0005",
  "errMsg": "Internal server error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

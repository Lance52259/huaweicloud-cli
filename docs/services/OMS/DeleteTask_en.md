# DeleteTask

This API is used to delete a migration task.
Tasks in migrating status cannot be deleted. If you try to delete such a task, the system will return a message indicating the deletion fails. To delete the task, pause it first.

- Service: OMS (OMS)
- API Version: v2
- Request: `DELETE /v2/{{project_id}}/tasks/{{task_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --task_id
    required    integer    path    The migration task ID.
```

## Examples

```bash
hcloud OMS DeleteTask --cli-profile=profileName --project_id=value --task_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

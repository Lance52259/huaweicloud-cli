# DeleteTaskGroup

This API is used to delete a migration task group by ID.
Task groups in creating, monitoring, or paused state cannot be deleted. If you try to delete such a task group, the system will return a message indicating the deletion fails. To delete the task group, pause it first.

- Service: OMS (OMS)
- API Version: v2
- Request: `DELETE /v2/{{project_id}}/taskgroups/{{group_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --group_id
    required    string    path    The task group ID.
```

## Examples

```bash
hcloud OMS DeleteTaskGroup --cli-profile=profileName --project_id=value --group_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

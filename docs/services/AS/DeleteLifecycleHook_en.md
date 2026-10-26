# DeleteLifecycleHook

This interface is used to delete a specified lifecycle hook.When a scaling action is being performed in an AS group, the lifecycle hooks of the AS group cannot be deleted.

- Service: AS (AS)
- API Version: v1
- Request: `DELETE /autoscaling-api/v1/{{project_id}}/scaling_lifecycle_hook/{{scaling_group_id}}/{{lifecycle_hook_name}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --lifecycle_hook_name
    required    string    path    Specifies the lifecycle hook name.
  --scaling_group_id
    required    string    path    Specifies the AS group ID.
```

## Examples

```bash
hcloud AS DeleteLifecycleHook --cli-profile=profileName --project_id=value --lifecycle_hook_name=value --scaling_group_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

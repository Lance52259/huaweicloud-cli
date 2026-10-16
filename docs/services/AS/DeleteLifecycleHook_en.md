# DeleteLifecycleHook

This interface is used to delete a specified lifecycle hook.When a scaling action is being performed in an AS group, the lifecycle hooks of the AS group cannot be deleted.

- Service: AS (AS)
- API Version: v1
- Request: `DELETE /autoscaling-api/v1/{{project_id}}/scaling_lifecycle_hook/{{scaling_group_id}}/{{lifecycle_hook_name}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# PauseScalingGroup

This interface is used to enable or disable a specified AS group.NOTE:For a disabled AS group, AS does not automatically trigger any scaling actions. When an AS group has an in-progress scaling action, the scaling action does not stop immediately after the AS group is disabled.

- Service: AS (AS)
- API Version: v1
- Request: `POST 01 /autoscaling-api/v1/{{project_id}}/scaling_group/{{scaling_group_id}}/action`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --scaling_group_id
    required    string    path    Specifies the AS group ID.
  --action
    required    string    body    Specifies a flag for enabling or disabling an AS group.
    
    resume: enables the AS group.
    pause: disables the AS group.
```

## Examples

```bash
hcloud AS PauseScalingGroup --cli-profile=profileName --project_id=value --scaling_group_id=value --action=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

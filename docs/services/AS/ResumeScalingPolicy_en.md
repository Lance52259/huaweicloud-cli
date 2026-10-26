# ResumeScalingPolicy

This interface is used to immediately execute, enable, or disable a specified AS policy.An AS policy can be executed only when the AS group and AS policy are in the INSERVICE state. Otherwise, the execution fails.

- Service: AS (AS)
- API Version: v1
- Request: `POST 01 /autoscaling-api/v1/{{project_id}}/scaling_policy/{{scaling_policy_id}}/action`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --scaling_policy_id
    required    string    path    Specifies the AS policy ID.
  --action
    required    string    body    Specifies the operation for an AS policy.
    
    execute: immediately executes the AS policy.
    resume: enables the AS group.
    pause: disables the AS group.
```

## Examples

```bash
hcloud AS ResumeScalingPolicy --cli-profile=profileName --project_id=value --scaling_policy_id=value --action=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

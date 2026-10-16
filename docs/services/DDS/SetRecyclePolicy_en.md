# SetRecyclePolicy

This API is used to set the recycle bin policy for an instance.

- Service: DDS (DDS)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/recycle-policy`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --recycle_policy.enabled
    required    boolean    body    **Definition**
    Whether to enable the recycling policy.
    **Range**
    true: Enable the recycling policy.
  --recycle_policy.retention_period_in_days
    optional    integer    body    **Definition**
    Policy retention period (1 to 7 days). The value must be a positive integer.
    **Range**
    1–7
```

## Examples

```bash
hcloud DDS SetRecyclePolicy --cli-profile=profileName --project_id=value --recycle_policy.enabled=true
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

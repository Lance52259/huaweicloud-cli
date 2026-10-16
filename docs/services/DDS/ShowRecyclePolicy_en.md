# ShowRecyclePolicy

This API is used to query DB instances in the recycle bin.

- Service: DDS (DDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/recycle-policy`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language
```

## Examples

```bash
hcloud DDS ShowRecyclePolicy --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  recycle_policy.enabled
    boolean    **Definition**
    Whether to enable the recycling policy.
    **Range**
    true: Enable the recycling policy.
  recycle_policy.retention_period_in_days
    integer    **Definition**
    Policy retention period (1 to 7 days). The value must be a positive integer.
    **Range**
    1–7
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "recycle_policy": {
    "enabled": true,
    "retention_period_in_days": 3
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

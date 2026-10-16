# SetRecyclePolicy

This API is used to modify the recycling policy.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/recycle-policy`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --recycle_policy.retention_period_in_days
    required    integer    body    Deleted instance retention period.
    - Value range: **1**–**7**.
```

## Examples

```bash
hcloud GaussDBforopenGauss SetRecyclePolicy --cli-profile=profileName --project_id=value --recycle_policy.retention_period_in_days=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  result
    string    Modification result, success means the modification is successful
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

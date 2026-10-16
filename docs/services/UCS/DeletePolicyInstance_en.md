# DeletePolicyInstance

This API is used to delete a specific policy instance.

- Service: UCS (UCS)
- API Version: v1
- Request: `DELETE /v1/policyinstances/{{policyinstanceid}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --policyinstanceid
    required    string    path    Policy instance ID
```

## Examples

```bash
hcloud UCS DeletePolicyInstance --cli-profile=profileName --policyinstanceid=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  jobID
    string    Job ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "jobID": "c7678551-1f7e-4699-9ea1-3baa2d32f552"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

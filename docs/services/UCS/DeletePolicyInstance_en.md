# DeletePolicyInstance

This API is used to delete a specific policy instance.

- Service: UCS (UCS)
- API Version: v1
- Request: `DELETE /v1/policyinstances/{{policyinstanceid}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --policyinstanceid
    required    string    path    Policy instance ID
```

## Examples

```bash
hcloud UCS DeletePolicyInstance --cli-profile=profileName --policyinstanceid=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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

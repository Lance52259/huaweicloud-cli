# DisableClusterGroupPolicy

This API is used to disable the policy center of a fleet.

- Service: UCS (UCS)
- API Version: v1
- Request: `DELETE /v1/clustergroups/{{clustergroupid}}/policy`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --clustergroupid
    required    string    path    Fleet ID
```

## Examples

```bash
hcloud UCS DisableClusterGroupPolicy --cli-profile=profileName --clustergroupid=value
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
  "jobID": "88320b1d-b98e-4299-96fa-b0aacbb3582c"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

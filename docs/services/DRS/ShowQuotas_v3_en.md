# ShowQuotas

This API is used to query DRS quotas of a tenant in a project.

- Service: DRS (DRS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/quotas`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
```

## Examples

```bash
hcloud DRS ShowQuotas/v3 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  quotas.resource.type
    string    Quota type information.
    **instances**: quota of the number of instances; **cpu**: CPU quota; **cores**: quota of the number of CPU cores; **server_groups**: quota of server groups; **mem**: memory quota; **ram**: main memory quota
  quotas.resource.min
    integer    Minimum value of the quota.
  quotas.resource.max
    integer    Maximum value of the quota.
  quotas.resource.quota
    integer    Actual value of the user quota.
  quotas.resource.used
    integer    Used quota.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "quotas": {
    "resource": {
      "max": 9999,
      "min": 0,
      "quota": 9999,
      "type": "instances",
      "used": 41
    }
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

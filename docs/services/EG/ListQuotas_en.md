# ListQuotas

This API is used to obtain the quota of the current tenant. If no quota is configured, the default one is returned.

- Service: EG (EG)
- API Version: v1
- Request: `GET /v1/{{project_id}}/quotas`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --type
    optional    string    query    Type of the resources for which the quota is to be queried.
```

## Examples

```bash
hcloud EG ListQuotas --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  quotas.resources.[N].name
    string    Name.
  quotas.resources.[N].type
    string    Quota type.
  quotas.resources.[N].max
    integer    Maximum quota.
  quotas.resources.[N].min
    integer    Minimum quota.
  quotas.resources.[N].quota
    integer    Current quota.
  quotas.resources.[N].used
    integer    Used quota.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

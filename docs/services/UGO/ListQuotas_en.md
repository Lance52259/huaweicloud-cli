# ListQuotas

This API is used to query evaluation project and migration project quotas of a tenant.

- Service: UGO (UGO)
- API Version: v1
- Request: `GET /v1/{{project_id}}/quotas`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud UGO ListQuotas --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  quotas.[N].project_type
    string    UGO project type.
  quotas.[N].quota
    integer    Total quotas.
  quotas.[N].used
    integer    Used quotas.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "quotas": [
    {
      "project_type": "evaluation_project",
      "quota": 8,
      "used": 3
    },
    {
      "project_type": "migration_project",
      "quota": 8,
      "used": 1
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

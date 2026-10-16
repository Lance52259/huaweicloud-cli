# ListCloudLogManages

This API is used to list cloud log resources.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `GET /v1/{{project_id}}/collector/cloudlogs/managers`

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
hcloud SecMaster ListCloudLogManages/v1 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  result.[N].tenant_managed_domain_id
    string    ID of the tenant industry monitoring account
  result.[N].platform_managed_domain_id
    string    ID of the platform industry monitoring account
  result.[N].dw_region
    string    regionId
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": [
    {
      "dw_region": "region_c",
      "platform_managed_domain_id": "9f284b6b77a247eb9d0ede96e092e322"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

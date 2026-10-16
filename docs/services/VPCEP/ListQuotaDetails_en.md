# ListQuotaDetails

This API is used to query the quota of your resources, including the quota of VPC endpoint services and the quota of VPC endpoints.

- Service: VPCEP (VPCEP)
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
    optional    string    query    Specifies the resource type.
    ● endpoint_service
    ● endpoint
```

## Examples

```bash
hcloud VPCEP ListQuotaDetails --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  quotas.resources.[N].type
    string    Specifies the resource type. You can query the quota of a specified resource by resource type.
    ● endpoint_service
    ● endpoint
  quotas.resources.[N].used
    integer    Specifies the number of created resources.
    The value ranges from 0 to the value of quota.
  quotas.resources.[N].quota
    integer    Specifies the resource quota.
    The value ranges from the default quota value to the maximum quota value.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "quotas": {
    "resources": [
      {
        "quota": 150,
        "type": "endpoint",
        "used": 4
      },
      {
        "quota": 100,
        "type": "endpoint_service",
        "used": 10
      }
    ]
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

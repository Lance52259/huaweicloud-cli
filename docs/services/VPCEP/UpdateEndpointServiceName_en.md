# UpdateEndpointServiceName

This API is used to change the name of a VPC endpoint service.

- Service: VPCEP (VPCEP)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/vpc-endpoint-services/{{vpc_endpoint_service_id}}/name`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --vpc_endpoint_service_id
    required    string    path    Specifies the ID of the VPC endpoint service.
  --endpoint_service_name
    optional    string    body    Specifies the name of the VPC endpoint service.
```

## Examples

```bash
hcloud VPCEP UpdateEndpointServiceName --cli-profile=profileName --project_id=value --vpc_endpoint_service_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  endpoint_service_name
    string    Specifies the name of the VPC endpoint service.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "endpoint_service_name": "br-abc-aaa1.obs_test.77e40857-03e9-45ee-a940-4bbb8cef72bf"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

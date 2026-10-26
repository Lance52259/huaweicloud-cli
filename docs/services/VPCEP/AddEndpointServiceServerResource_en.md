# AddEndpointServiceServerResource

This API is used to add backend resources to a VPC endpoint service.

- Service: VPCEP (VPCEP)
- API Version: v1
- Request: `POST /v2/{{project_id}}/vpc-endpoint-services/{{vpc_endpoint_service_id}}/add-server-resources`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --vpc_endpoint_service_id
    required    string    path    Specifies the ID of the VPC endpoint service.
  --server_resources.[N].resource_id
    required    string    body    Specifies the load balancer ID.
  --server_resources.[N].availability_zone_id
    optional    string    body    Specifies the ID of the AZ where the load balancer is located.
```

## Examples

```bash
hcloud VPCEP AddEndpointServiceServerResource --cli-profile=profileName --project_id=value --vpc_endpoint_service_id=value --server_resources.[N].resource_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

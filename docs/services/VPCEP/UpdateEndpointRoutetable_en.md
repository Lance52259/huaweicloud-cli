# UpdateEndpointRoutetable

This API is used to modify route tables associated with a VPC endpoint.

- Service: VPCEP (VPCEP)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/vpc-endpoints/{{vpc_endpoint_id}}/routetables`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --vpc_endpoint_id
    required    string    path    Specifies the ID of the VPC endpoint.
  --routetables.[N]
    required    array<string>    body    Lists the IDs of route tables.
```

## Examples

1. Run `hcloud VPCEP UpdateEndpointRoutetable --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPCEP UpdateEndpointRoutetable --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "routetables": [
      {}
    ]
  },
  "path": {
    "project_id": "value",
    "vpc_endpoint_id": "value"
  }
}
```

```bash
hcloud VPCEP UpdateEndpointRoutetable --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  routetables.[N]
    array<string>    Specifies the IDs of route tables.
    If this parameter is not specified, the ID of the route table of the default VPC is returned.
    This parameter is available when you update VPC endpoints for connecting to gateway VPC endpoint services.
  error.[N].bind_failed.[N].id
    string    Routing table ID.
  error.[N].bind_failed.[N].error_message
    string    Detailed error information.
  error.[N].unbind_failed.[N].id
    string    Routing table ID.
  error.[N].unbind_failed.[N].error_message
    string    Detailed error information.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "routetables": [
    "705290f3-0d00-41f2-aedc-71f09844e879"
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

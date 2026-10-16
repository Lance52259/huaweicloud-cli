# UpdateVpcEndpointService

This API is used to update VPCEP.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `POST /v1/{{project_id}}/workspaces/{{workspace_id}}/nodes/vpc-endpoint-services`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace_id
    required    string    path    Workspace ID.
  --subnet_id
    optional    string    query    Subnet ID.
  --vpc_id
    optional    string    query    VPC ID.
  --list.[N].subnet_id
    optional    string    body    Subnet ID.
  --list.[N].type
    optional    string    body    **Definition**
    VPC service status.
    - **MANAGE**: management channel
    - **DATA**: data channel
    
    **Constraints**
    N/A
    **Range**
    - **MANAGE**
    - **DATA**
    
    **Default Value**
    N/A
  --list.[N].vpc_endpoint_address
    optional    string    body    VPC endpoint address.
  --list.[N].vpc_endpoint_id
    optional    string    body    VPC endpoint ID.
  --list.[N].vpc_endpoint_service_id
    optional    string    body    VPC endpoint service ID.
  --list.[N].vpc_id
    optional    string    body    UUID
  --subnet_id
    optional    string    body    Subnet ID.
  --vpc_id
    optional    string    body    UUID
```

## Examples

1. Run `hcloud SecMaster UpdateVpcEndpointService/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster UpdateVpcEndpointService/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "list": [
      {
        "subnet_id": "value",
        "type": "value",
        "vpc_endpoint_address": "value",
        "vpc_endpoint_id": "value",
        "vpc_endpoint_service_id": "value",
        "vpc_id": "value"
      }
    ],
    "subnet_id": "value",
    "vpc_id": "value"
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "subnet_id": "value",
    "vpc_id": "value"
  }
}
```

```bash
hcloud SecMaster UpdateVpcEndpointService/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  success
    boolean    Created successfully.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "success": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

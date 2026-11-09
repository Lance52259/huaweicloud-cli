# UpdateVpcEndpointService

This API is used to update VPCEP.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `POST /v1/{{project_id}}/workspaces/{{workspace_id}}/nodes/vpc-endpoint-services`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster UpdateVpcEndpointService/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster UpdateVpcEndpointService/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "list": [
      {
        "subnet_id": "string",
        "type": "MANAGE",
        "vpc_endpoint_address": "string",
        "vpc_endpoint_id": "string",
        "vpc_endpoint_service_id": "string",
        "vpc_id": "00000000-0000-0000-0000-000000000000"
      }
    ],
    "subnet_id": "string",
    "vpc_id": "00000000-0000-0000-0000-000000000000"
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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster UpdateVpcEndpointService/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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

# ListVpcEndpointService

This API is used to list VPCEP services.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `GET /v1/{{project_id}}/workspaces/{{workspace_id}}/nodes/vpc-endpoint-services`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace_id
    required    string    path    Workspace ID.
```

## Examples

```bash
hcloud SecMaster ListVpcEndpointService/v1 --cli-profile=profileName --project_id=value --workspace_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Count.
  records.[N].deprecated
    boolean    Deprecated.
  records.[N].id
    string    UUID
  records.[N].name
    string    Tenant name.
  records.[N].type
    string    **Definition**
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
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "records": [
    {
      "deprecated": false,
      "id": "622xxx9",
      "name": "cxxx7.csb-isap-pulsar.622xxx9",
      "type": "DATA"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

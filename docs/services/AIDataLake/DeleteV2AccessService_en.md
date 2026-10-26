# DeleteV2AccessService

Disable Access Service. The system will asynchronously delete ELB and terminal endpoint service (VPCEPS). Prerequisite: all endpoints under this network must be deleted. This API is asynchronous, returns 202 to indicate deletion in progress, the frontend needs to poll the GET API for the final status.

- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `DELETE /v2/workspaces/{{workspace_id}}/networks/{{network_id}}/access-services`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --network_id
    required    string    path    **Parameter Description**: Network ID.
    **Constraints**: N/A.
    **Value Range**: Length is 32-36 characters, combination of English letters, numbers and hyphens.
    **Default Value**: N/A.
  --workspace_id
    required    string    path    **Parameter Description**: Workspace ID. 
    **Constraints**: N/A. 
    **Value Range**: Length is 32-36 characters, supports uppercase and lowercase English letters, numbers, and hyphens.
    **Default Value**: N/A.
```

## Examples

```bash
hcloud AIDataLake DeleteV2AccessService --cli-profile=profileName --network_id=value --workspace_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Error response example (HTTP 409)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "solution_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

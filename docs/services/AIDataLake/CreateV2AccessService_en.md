# CreateV2AccessService

Enable Access Service. The system will asynchronously create ELB and terminal endpoint service (VPCEPS). After creation, it returns the VPCEPS service name for customers to purchase terminal endpoints (VPCEP). VPCEPS whitelist domainId is automatically obtained from the request context user account, no request body needed. This API is asynchronous, returns 202 to indicate creation in progress, the frontend needs to poll the GET API for the final status.

- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `POST /v2/workspaces/{{workspace_id}}/networks/{{network_id}}/access-services`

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
hcloud AIDataLake CreateV2AccessService --cli-profile=profileName --network_id=value --workspace_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  create_time
    string    -
  error_code
    string    **Parameter Description**: Error on failure code.Only status=Has value when status is 3 or 5.
  error_msg
    string    **Parameter Description**: Error on failure message.Only status=Has value when status is 3 or 5.
  id
    string    **Parameter Description**: Access service record ID.
  status
    integer    **Parameter Description**: Access service status.
    **Value Range**: 
    - 0: Closed (DISABLED)
    - 1: Enabling (CREATING)
    - 2: Enabled (ENABLED)
    - 3: Enable failed (ENABLE_FAILED）
    - 4: Disabling (DELETING)
    - 5: Disable failed (DISABLE_FAILED）
  vpceps_service_name
    string    **Parameter Description**: Terminal endpoint service name. Used by customers when purchasing terminal endpoints (VPCEP) for binding.
    **Constraints**: Only status=Has value when status is 2 (enabled).
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "create_time": "2025-01-10T03:37:12.000+00:00",
  "error_code": "string",
  "error_msg": "string",
  "id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
  "status": 2,
  "vpceps_service_name": "cn-north-4a.vpceps-xxx"
}
```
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

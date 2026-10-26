# ShowV2AccessService

Query access service under the specified network configuration service status. Users can poll the access service creation/deletion progress and final status through this API. This API is synchronous.

- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `GET /v2/workspaces/{{workspace_id}}/networks/{{network_id}}/access-services`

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
hcloud AIDataLake ShowV2AccessService --cli-profile=profileName --network_id=value --workspace_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  access_services
    array    **Parameter Description**: Access service detailed information list.
  access_services.create_time
    string    -
  access_services.elb_id
    string    **Parameter Description**: Load balancer ID (ELB_info.id）。
    **Constraints**: Only status=Has value when ENABLED (enabled).
  access_services.error_code
    string    **Parameter Description**: Error on failure code.Only status=ENABLE_FAILED or DISABLE_Has value when FAILED.
  access_services.error_msg
    string    **Parameter Description**: Error on failure message.Only status=ENABLE_FAILED or DISABLE_Has value when FAILED.
  access_services.id
    string    **Parameter Description**: Access service record ID.
  access_services.network_id
    string    **Parameter Description**: Resource network ID (v2_network_info.id）。
  access_services.status
    string    **Parameter Description**: Access service status.
    **Value Range**: 
    - DISABLED: Closed
    - CREATING: Enabling
    - ENABLED: Enabled
    - ENABLE_FAILED: Enable failed
    - DELETING: Disabling
    - DISABLE_FAILED: Disable failed
  access_services.vpceps_id
    string    **Parameter Description**: Terminal endpoint service ID (VPCEPS_info.id）。
    **Constraints**: Only status=Has value when ENABLED (enabled).
  access_services.vpceps_service_name
    string    **Parameter Description**: Terminal endpoint service name. Used by customers when purchasing terminal endpoints (VPCEP) for binding.
    **Constraints**: Only status=Has value when ENABLED (enabled).
  access_services.workspace_id
    string    **Parameter Description**: Workspace ID.
  total
    integer    **Parameter Description**: Access service total count.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "access_services": [
    {
      "create_time": "2025-01-10T03:37:12.000+00:00",
      "elb_id": "5c8e1a2b-3d4f-4a5b-9c0d-1e2f3a4b5c6d",
      "error_code": "string",
      "error_msg": "string",
      "id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
      "network_id": "9f2a7c4e-1b3d-4e5f-8a9b-0c1d2e3f4a5b",
      "status": "ENABLED",
      "vpceps_id": "7a9b1c2d-3e4f-4a5b-8c9d-0e1f2a3b4c5d",
      "vpceps_service_name": "cn-north-4a.vpceps-xxx",
      "workspace_id": "3e1d6b1a-9c2f-4a5d-8b7e-0f1a2b3c4d5e"
    }
  ],
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

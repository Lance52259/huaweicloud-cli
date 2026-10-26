# ListV2Networks

Query the network configuration list under the workspace. The API supports pagination. This API is synchronous.

- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `GET /v2/workspaces/{{workspace_id}}/networks`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --workspace_id
    required    string    path    **Parameter Description**: Workspace ID. 
    **Constraints**: N/A. 
    **Value Range**: Length is 32-36 characters, supports uppercase and lowercase English letters, numbers, and hyphens.
    **Default Value**: N/A.
  --limit
    optional    integer    query    **Parameter Description**: Specifies the maximum number of items returned per page.
    **Constraints**: N/A.
    **Value Range**: 1~100。
    **Default Value**: 10。
  --offset
    optional    integer    query    **Parameter Description**: Offset, indicating to start querying from this offset.
    **Constraints**: N/A.
    **Value Range**: 0~1000000000。
    **Default Value**: 0。
```

## Examples

```bash
hcloud AIDataLake ListV2Networks --cli-profile=profileName --workspace_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  networks
    array    **Parameter Description**: Network configuration list.
  networks.cidr_in_vpc
    string    -
  networks.create_time
    string    -
  networks.id
    string    -
  total
    integer    **Parameter Description**: Total record count.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "networks": [
    {
      "cidr_in_vpc": "10.0.0.0/8",
      "create_time": "2025-01-10T03:37:12.000+00:00",
      "id": "b935d0ef-f4eb-4b95-aff1-9d33ae9f57b6"
    }
  ],
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

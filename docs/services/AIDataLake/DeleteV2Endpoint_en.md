# DeleteV2Endpoint

Delete Endpoint. Users can delete the endpoint under the specified workspace through this API, inputting endpoint ID, returns operation result. This API is asynchronous. Can be obtained through Show Endpoint API to get operation results, see Show Endpoint。

- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `DELETE /v2/workspaces/{{workspace_id}}/endpoints/{{endpoint_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --endpoint_id
    required    string    path    **Parameter Description**: Endpoint ID. 
    **Constraints**: N/A. 
    **Value Range**: Length is 32-36 characters, supports uppercase and lowercase English letters, numbers, and hyphens.
    **Default Value**: N/A.
  --workspace_id
    required    string    path    **Parameter Description**: Workspace ID. 
    **Constraints**: N/A. 
    **Value Range**: Length is 32-36 characters, supports uppercase and lowercase English letters, numbers, and hyphens.
    **Default Value**: N/A.
  --force
    optional    boolean    query    **Parameter Description**: Force delete.
    **Constraints**: When configured as true, force delete regardless of the situation delete.
    **Value Range**: 
      - true：Force delete.
      - false: Non-force delete delete.
    **Default Value**: false。
```

## Examples

```bash
hcloud AIDataLake DeleteV2Endpoint --cli-profile=profileName --endpoint_id=value --workspace_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

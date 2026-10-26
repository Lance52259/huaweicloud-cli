# showRayEndpointUi

Proxy Ray Endpoint UIrequest, synchronous API。Forwards the request to Ray Dashboard (only supports running RayCluster type endpoints), returns Ray Endpoint UI page content. Depending on the situation, may return HTML pages, JS/CSS resources, JSON data, etc.。

- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `GET /v2/workspaces/{{workspace_id}}/endpoints/{{endpoint_id}}/ray-ui`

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
    **Value Range**: Length is 1-36 characters, supports uppercase and lowercase English letters, numbers, and hyphens.
    **Default Value**: N/A.
```

## Examples

```bash
hcloud AIDataLake showRayEndpointUi --cli-profile=profileName --endpoint_id=value --workspace_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

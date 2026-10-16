# showRayEndpointUi

Proxy the Ray Endpoint UI request. This is a synchronous API. The request is forwarded to the Ray Dashboard (only RUNNING RayCluster endpoints are supported), and the Ray Endpoint UI page content is returned. Depending on the actual situation, HTML pages, JS/CSS resources, JSON data, and so on may be returned.

- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `GET /v2/workspaces/{{workspace_id}}/endpoints/{{endpoint_id}}/ray-ui`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

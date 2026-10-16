# CreateRaySession

Create an interactive session. This is a synchronous API used by interactive tools such as notebooks to connect to a Ray cluster. In the federated user authentication scenario, the credential name corresponding to the federated user identity is returned.

- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `POST /v2/workspaces/{{workspace_id}}/ray-sessions`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --workspace_id
    required    string    path    **Parameter Description**: Workspace ID.
    **Constraints**: N/A.
    **Value Range**: Length is 1-36 characters, supports uppercase and lowercase English letters, numbers, and hyphens.
    **Default Value**: N/A.
  --endpoint_name
    required    string    body    **Parameter Description**: Endpoint name.
    **Constraints**: Follows the RFC 1035 specification, must start with a letter and end with a letter or number.
    **Value Range**: Length is 1-63 characters, combination of lowercase letters, numbers, and hyphens.
    **Default Value**: N/A.
  --name
    required    string    body    **Parameter Description**: Session name.
    **Constraints**: N/A.
    **Value Range**: Length is 1-47 characters, combination of Chinese characters, letters, numbers, hyphens, half-width periods, and spaces.
    **Default Value**: N/A.
  --description
    optional    string    body    **Parameter Description**: Description information.
    **Constraints**: N/A.
    **Value Range**: 0-1024 characters.
    **Default Value**: N/A.
```

## Examples

1. Run `hcloud AIDataLake CreateRaySession --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AIDataLake CreateRaySession --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "description": "value",
    "endpoint_name": "value",
    "name": "value"
  },
  "path": {
    "workspace_id": "value"
  }
}
```

```bash
hcloud AIDataLake CreateRaySession --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

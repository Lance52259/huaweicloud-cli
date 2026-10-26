# CreateRaySession

Create an interactive session. This API is synchronous, used for interactive tools like Notebook to connect to Ray clusters. In federation user authentication scenarios, returns the credential name corresponding to the federation user identity.

- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `POST /v2/workspaces/{{workspace_id}}/ray-sessions`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --workspace_id
    required    string    path    **Parameter Description**: Workspace ID.
    **Constraints**: N/A.
    **Value Range**: Length is 1-36 characters, supports uppercase and lowercase English letters, numbers, and hyphens.
    **Default Value**: N/A.
  --endpoint_name
    required    string    body    **Parameter Description**: Endpoint name。
    **Constraints**: Follows RFC 1035 specification, starts with a letter, ends with a letter or number。
    **Value Range**: Length is 1-63 characters, contains lowercase letters, numbers, and hyphens.
    **Default Value**: N/A.
  --name
    required    string    body    **Parameter Description**: Session name。
    **Constraints**: N/A.
    **Value Range**: Length is 1-47 characters, combination of Chinese characters, letters, numbers, hyphens, periods, and spaces。
    **Default Value**: N/A.
  --description
    optional    string    body    **Parameter Description**: Description information。
    **Constraints**: N/A.
    **Value Range**: 0-1024 characters。
    **Default Value**: N/A.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AIDataLake CreateRaySession --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AIDataLake CreateRaySession --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AIDataLake CreateRaySession --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

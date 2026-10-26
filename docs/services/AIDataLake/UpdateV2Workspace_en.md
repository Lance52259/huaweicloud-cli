# UpdateV2Workspace

Update Workspace. Users can update through this API Workspace, supporting name, description, tags, returning updated workspace details. This API is synchronous, with no companion API or special scenarios.

- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `PUT /v2/workspaces/{{workspace_id}}`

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
  --description
    optional    string    body    **Parameter Description**: User-entered description.
    **Value Range**: Length is 0-255 characters, combination of Chinese characters, English letters, numbers and special characters.
  --name
    optional    string    body    **Parameter Description**: Workspace name.
    **Value Range**: Length is 4-32 characters, combination of English letters, numbers, underscores and hyphens.
  --tags.[N].key
    optional    string    body    **Parameter Description**: Resource tag key.
    **Constraints**: N/A.
    **Value Range**: Length 1-128 characters, multilingual letters, spaces, numbers, underscores, dots, colons, slashes, equals signs, plus signs, minus signs, @Symbol combination.
    **Default Value**: N/A.
  --tags.[N].value
    optional    string    body    **Parameter Description**: Resource tag value.
    **Constraints**: N/A.
    **Value Range**: Length 0-255 characters, multilingual letters, spaces, numbers, underscores, dots, colons, slashes, equals signs, plus signs, minus signs, @Symbol combination.
    **Default Value**: N/A.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AIDataLake UpdateV2Workspace --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AIDataLake UpdateV2Workspace --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "description": "value",
    "name": "value",
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AIDataLake UpdateV2Workspace --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# CreateScript

Adds a script.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/scripts`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --content
    required    string    body    Script content.
  --name
    required    string    body    Script name.
  --type
    required    string    body    Script type: **POWERSHELL**, **BAT**, or **SHELL**.
  --description
    optional    string    body    Description.
  --version
    optional    string    body    Script version.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace CreateScript --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace CreateScript --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "content": "string",
    "description": "xxx",
    "name": "Script01",
    "type": "POWERSHELL",
    "version": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace CreateScript --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  script_id
    string    Script ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "script_id": "xxx122"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

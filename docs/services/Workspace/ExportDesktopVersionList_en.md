# ExportDesktopVersionList

Exports the list of desktops to an Excel file based on the agent version number, OS type, desktop name, and username.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/desktops/list-by-version/export`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --agent_version
    required    string    query    Desktop agent version (exact match).
  --language
    required    string    query    Language.
    
    - **zh_CN**: Chinese.
    - **en_US**: English.
  --os_type
    required    string    query    Desktop OS.
  --desktop_id
    optional    string    query    Desktop ID.
  --desktop_name
    optional    string    query    Desktop name (fuzzy match is supported).
  --username
    optional    string    query    Username (fuzzy match is supported).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ExportDesktopVersionList --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ExportDesktopVersionList --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "agent_version": "value",
    "desktop_id": "value",
    "desktop_name": "value",
    "language": "value",
    "os_type": "value",
    "username": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace ExportDesktopVersionList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  task_id
    string    Task ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "task_id": "task-id"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

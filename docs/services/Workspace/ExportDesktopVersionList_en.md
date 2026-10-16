# ExportDesktopVersionList

Exports the list of desktops to an Excel file based on the agent version number, OS type, desktop name, and username.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/desktops/list-by-version/export`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud Workspace ExportDesktopVersionList --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ExportDesktopVersionList --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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

```bash
hcloud Workspace ExportDesktopVersionList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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

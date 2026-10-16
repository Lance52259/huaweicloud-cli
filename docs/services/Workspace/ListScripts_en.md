# ListScripts

Queries scripts.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/scripts`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --id
    optional    string    query    Script ID.
  --limit
    optional    integer    query    The number of records for each query ranges from 1 to 100. The default value is **10**.
  --name
    optional    string    query    Script name.
  --offset
    optional    integer    query    Query offset. The default value is **0**.
  --type
    optional    string    query    Script type.
```

## Examples

1. Run `hcloud Workspace ListScripts --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ListScripts --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "type": "value"
  }
}
```

```bash
hcloud Workspace ListScripts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total number.
  scripts.[N].id
    string    Script ID.
  scripts.[N].name
    string    Script name.
  scripts.[N].description
    string    Description.
  scripts.[N].type
    string    Script type: **POWERSHELL**, **BAT**, or **SHELL**.
  scripts.[N].version
    string    Script version.
  scripts.[N].create_time
    string    Creation time.
  scripts.[N].update_time
    string    Update time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 0,
  "scripts": [
    {
      "create_time": "2024-12-25T07:09:33.224Z",
      "description": "string",
      "id": "string",
      "name": "string",
      "type": "string",
      "update_time": "2024-12-25T07:09:33.224Z",
      "version": "string"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

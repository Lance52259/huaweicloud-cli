# ShowScriptDetail

Queries script details.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/scripts/{{script_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --script_id
    required    string    path    Script ID.
  --script_task_id
    optional    string    query    Script execution task ID.
```

## Examples

```bash
hcloud Workspace ShowScriptDetail --cli-profile=profileName --project_id=value --script_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Script ID.
  name
    string    Script name.
  description
    string    Description.
  type
    string    Script type: **POWERSHELL**, **BAT**, or **SHELL**.
  version
    string    Script version.
  create_time
    string    Creation time.
  update_time
    string    Update time.
  content
    string    Script content.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "create_time": "2022-03-07T10:40:43.858Z",
  "description": "script01",
  "id": "21616aa6-061d-4b2f-bd83-b230d7a9a14c",
  "name": "script01",
  "type": "bat",
  "update_time": "2022-03-07T10:40:43.858Z",
  "version": "version"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

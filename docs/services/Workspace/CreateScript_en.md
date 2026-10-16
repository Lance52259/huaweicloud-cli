# CreateScript

Adds a script.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/scripts`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud Workspace CreateScript --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace CreateScript --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "content": "value",
    "description": "value",
    "name": "value",
    "type": "value",
    "version": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace CreateScript --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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

# CreateTerminalsBindingDesktops

Adds a terminal-desktop binding configuration.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/terminals/binding-desktops`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --bind_list.[N].description
    optional    string    body    Description.
  --bind_list.[N].desktop_name
    optional    string    body    Desktop name, which is used for batch import.
  --bind_list.[N].line
    optional    integer    body    Line number, which is used for batch import.
  --bind_list.[N].mac
    optional    string    body    MAC address of the terminal.
```

## Examples

1. Run `hcloud Workspace CreateTerminalsBindingDesktops --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace CreateTerminalsBindingDesktops --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "bind_list": [
      {
        "description": "value",
        "desktop_name": "value",
        "line": 1,
        "mac": "value"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace CreateTerminalsBindingDesktops --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Error response example (HTTP 400)

```json
{
  "bind_result_list": [
    "string"
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

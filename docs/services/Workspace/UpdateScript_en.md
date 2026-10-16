# UpdateScript

Updates a script.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/scripts/{{script_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --script_id
    required    string    path    Script ID.
  --content
    required    string    body    Script content.
  --name
    required    string    body    Script name.
  --description
    optional    string    body    Description.
  --version
    optional    string    body    Script version.
```

## Examples

1. Run `hcloud Workspace UpdateScript --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace UpdateScript --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "content": "value",
    "description": "value",
    "name": "value",
    "version": "value"
  },
  "path": {
    "project_id": "value",
    "script_id": "value"
  }
}
```

```bash
hcloud Workspace UpdateScript --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

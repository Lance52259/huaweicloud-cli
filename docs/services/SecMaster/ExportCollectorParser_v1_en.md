# ExportCollectorParser

This API is used to export a collection parser.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `POST /v1/{{project_id}}/workspaces/{{workspace_id}}/collector/logstash/parsers/export`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace_id
    required    string    path    Workspace ID.
  --parser_ids.[N]
    required    array<string>    body    UUID
```

## Examples

1. Run `hcloud SecMaster ExportCollectorParser/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster ExportCollectorParser/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "parser_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud SecMaster ExportCollectorParser/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  
        Parser file.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"Parser_20260109154355.json"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

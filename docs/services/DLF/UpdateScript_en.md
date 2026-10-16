# UpdateScript

Modifying a Script

- Service: DLF (DLF)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/scripts/{{script_name}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --script_name
    required    string    path    -
  --configuration
    optional    string    body    Script parameters
  --connectionName
    optional    string    body    Name of the connection associated with the script
  --content
    optional    string    body    Script content
  --database
    optional    string    body    Database where the script is executed
  --directory
    optional    string    body    Directory associated with the script
  --name
    optional    string    body    -
  --queueName
    optional    string    body    Name of the DLI queue associated with the script
  --type
    optional    string    body    Script type
```

## Examples

1. Run `hcloud DLF UpdateScript --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLF UpdateScript --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "configuration": "value",
    "connectionName": "value",
    "content": "value",
    "database": "value",
    "directory": "value",
    "name": "value",
    "queueName": "value",
    "type": "value"
  },
  "path": {
    "project_id": "value",
    "script_name": "value"
  }
}
```

```bash
hcloud DLF UpdateScript --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

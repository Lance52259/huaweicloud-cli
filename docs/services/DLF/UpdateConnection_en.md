# UpdateConnection

Modifying a Connection

- Service: DLF (DLF)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/connections/{{connection_name}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --connection_name
    required    string    path    Connection name
  --name
    required    string    body    -
  --type
    required    string    body    -
  --config
    optional    object    body    -
  --description
    optional    string    body    -
```

## Examples

1. Run `hcloud DLF UpdateConnection --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLF UpdateConnection --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "config": "value",
    "description": "value",
    "name": "value",
    "type": "value"
  },
  "path": {
    "connection_name": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DLF UpdateConnection --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# ImportConnections

Importing a Connection

- Service: DLF (DLF)
- API Version: v1
- Request: `POST /v1/{{project_id}}/connections/import`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --params.[N].connectionType
    optional    string    body    -
  --params.[N].name
    optional    string    body    -
  --params.[N].params
    optional    object    body    -
  --path
    optional    string    body    -
  --sameNamePolicy
    optional    string    body    -
```

## Examples

1. Run `hcloud DLF ImportConnections --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLF ImportConnections --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "params": [
      {
        "connectionType": "value",
        "name": "value",
        "params": "value"
      }
    ],
    "path": "value",
    "sameNamePolicy": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DLF ImportConnections --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  taskId
    string    Job ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

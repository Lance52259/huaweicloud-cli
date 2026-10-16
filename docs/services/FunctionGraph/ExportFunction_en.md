# ExportFunction

This API is used to export a function.

- Service: FunctionGraph (FunctionGraph)
- API Version: v2
- Request: `GET /v2/{{project_id}}/fgs/functions/{{function_urn}}/export`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --function_urn
    required    string    path    Function URN. For details, see the function model description.
  --code
    optional    boolean    query    Whether to export function code. The default value is false. If the type parameter does not exist, at least one of code=true or config=true must be specified.
  --config
    optional    boolean    query    Whether to export function configuration. The default value is false. If the type parameter does not exist, at least one of code=true or config=true must be specified.
  --type
    optional    string    query    Compatibility mode. type=code indicates exporting the code, and type=config indicates exporting the configuration.
```

## Examples

1. Run `hcloud FunctionGraph ExportFunction --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud FunctionGraph ExportFunction --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "function_urn": "value",
    "project_id": "value"
  },
  "query": {
    "code": true,
    "config": true,
    "type": "value"
  }
}
```

```bash
hcloud FunctionGraph ExportFunction --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Error response example (HTTP 404)

```json
{
  "error_code": "FSS.1051",
  "error_msg": "Not found the function"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

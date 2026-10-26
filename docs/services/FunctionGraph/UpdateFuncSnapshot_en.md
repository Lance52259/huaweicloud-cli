# UpdateFuncSnapshot

This API is used to enable or disable the snapshot feature. It is available only for non-latest versions of Java functions.

- Service: FunctionGraph (FunctionGraph)
- API Version: v2
- Request: `POST /v2/{{project_id}}/fgs/functions/{{function_urn}}/snapshots/{{action}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --action
    required    string    path    Enabled or disabled.
  --function_urn
    required    string    path    Function URN. For details, see the function model description.
```

## Examples

```bash
hcloud FunctionGraph UpdateFuncSnapshot --cli-profile=profileName --project_id=value --action=value --function_urn=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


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

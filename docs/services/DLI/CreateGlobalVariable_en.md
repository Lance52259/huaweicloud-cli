# CreateGlobalVariable

This API is used to create global variables. Global variables are used to replace sensitive data in SQL jobs.

- Service: DLI (DLI)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/variables`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --var_name
    required    string    body    Variable name.
  --var_value
    required    string    body    Variable value.
  --is_sensitive
    optional    boolean    body    Whether to set a variable as a sensitive variable.
```

## Examples

```bash
hcloud DLI CreateGlobalVariable --cli-profile=profileName --project_id=value --var_name=value --var_value=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_success": true,
  "message": ""
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

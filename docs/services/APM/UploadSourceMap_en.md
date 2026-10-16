# UploadSourceMap

This API is used to upload a source map file for web monitoring.

- Service: APM (APM)
- API Version: v1
- Request: `POST /v1/apm2/openapi/rum/v1/sourcemap-upLoad/{{app_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --x-business-id
    required    string    header    Application ID.
  --app_id
    required    string    path    Website ID.
  --file
    optional    string    body    Source map file to be uploaded. It cannot exceed 20 MB.
```

## Examples

```bash
hcloud APM UploadSourceMap --cli-profile=profileName --x-business-id=value --app_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": "app.35f924a1.js.map",
  "status": "success"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "apm2.00000001",
  "error_msg": "internal error",
  "hint": null
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

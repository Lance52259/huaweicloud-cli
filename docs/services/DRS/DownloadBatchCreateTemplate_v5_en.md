# DownloadBatchCreateTemplate

This API is used to download the template for importing tasks in batches.

- Service: DRS (DRS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/jobs/template`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --engine_type
    optional    string    query    DB engine.
    - postgresql
```

## Examples

```bash
hcloud DRS DownloadBatchCreateTemplate/v5 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  error_code
    string    Error code.
  error_msg
    string    Error message.
```

## Output Examples

### Successful response example (HTTP 200)

```json
""
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DRS.10030009",
  "error_msg": "Download template file failed."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

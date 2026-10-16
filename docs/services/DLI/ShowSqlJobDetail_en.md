# ShowSqlJobDetail

This API is used to query details about jobs, including databasename, tablename, file size, and export mode.

- Service: DLI (DLI)
- API Version: v1
- Request: `GET /v1.0/{{project_id}}/jobs/{{job_id}}/detail`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --job_id
    required    string    path    Job ID.
```

## Examples

```bash
hcloud DLI ShowSqlJobDetail --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_path": "s3a://DLI/computeCharging/test.csv",
  "data_type": "csv",
  "database_name": "iam_exist",
  "date_format": "yyyy-MM-dd",
  "delimiter": ",",
  "duration": 1623,
  "escape_char": "\\",
  "is_success": true,
  "job_id": "a85d7298-ecef-47f9-bb31-499d2099d112",
  "message": "",
  "owner": "iam_exist",
  "quote_char": "\"",
  "start_time": 1517385246111,
  "table_name": "DLI_table20",
  "timestamp_format": "yyyy-MM-dd HH:mm:ss",
  "with_column_header": false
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

# ExportServerLogs

This API is used to create an asynchronous task for exporting server logs. The system queries the log export status using **ShowLogsExportStatus**. When the status is **completed**, **DownloadServerLogs** is called to download log files.

- Service: CloudDC (CloudDC)
- API Version: v1
- Request: `POST /v1/{{project_id}}/physicalservers/{{id}}/logs/exports`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --id
    required    string    path    imetal server id
```

## Examples

```bash
hcloud CloudDC ExportServerLogs --cli-profile=profileName --project_id=value --id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 202) fields:

```text
  export_id
    string    export task id
  status
    string    Export progress.
  percentage
    string    Export progress percentage. The value range is from 0 to 100.like "10%"
  created_at
    string    Export start time. The timestamp is in ISO 8601 format, for example, 2025-03-20T02:48:06+00:00.
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "created_at": "string",
  "export_id": "string",
  "percentage": "string",
  "status": "processing"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "iMetal.00004000",
  "error_msg": "error message"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "iMetal.00004000",
  "error_msg": "error message"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

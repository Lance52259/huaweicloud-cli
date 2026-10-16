# ShowExportProgress

This API is used to query the progress of exporting task batch creation templates.

- Service: DRS (DRS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/jobs/{{async_job_id}}/export/progress`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --async_job_id
    required    string    path    Asynchronous ID returned by the API for exporting task creation templates.
```

## Examples

```bash
hcloud DRS ShowExportProgress/v5 --cli-profile=profileName --project_id=value --async_job_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  process_status
    string    Export progress.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "process_status": "pending"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# ShowBinlogExportTaskInfo

Query binlog export task Information

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/connections/{{connection_id}}/binlog-parse/get-export-task-info`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --connection_id
    required    string    path    Connection ID
  --export_task_id
    required    integer    query    Export task ID
```

## Examples

```bash
hcloud DAS ShowBinlogExportTaskInfo --cli-profile=profileName --project_id=value --connection_id=value --export_task_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  task_id
    integer    Export task ID
  instance_id
    string    Instance ID
  task_status
    integer    Task status
  start_time
    integer    Start time, in milliseconds
  end_time
    integer    End time, in milliseconds
  create_at
    integer    Task creation time, in milliseconds
  export_line_num
    integer    Exported rows
  download_url
    string    Download address for the exported file
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

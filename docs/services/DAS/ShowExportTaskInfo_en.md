# ShowExportTaskInfo

Show export full sql task info

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/fullsql/get-export-task-info`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --task_id
    required    number    query    Task id
```

## Examples

```bash
hcloud DAS ShowExportTaskInfo --cli-profile=profileName --project_id=value --task_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  create_at
    integer    Create at time
  download_url
    string    Download url
  end_time
    integer    End at time
  export_line_num
    integer    Export rows
  instance_id
    string    Instance ID
  last_record_time
    integer    Last record time
  start_time
    integer    Start time
  task_id
    integer    Task id
  task_status
    integer    Task status
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "create_at": 1785306736644,
  "download_url": "https://obs.cn-north-7.ulanqab.huawei.com:443/fullsql_bcfa9xxx.zip",
  "end_time": 1785306740707,
  "export_line_num": 15,
  "instance_id": "bcfa975193f1402fa11a6d4fd6baf5fbin01",
  "last_record_time": 1785306537246,
  "start_time": 1785306740004,
  "task_id": 12,
  "task_status": 3
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

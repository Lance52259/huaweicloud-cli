# ShowHistoryTransactionExportTaskInfo

After the DAS historical transaction collection switch is turned on, the details of the historical transaction export task are queried.

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/transaction/{{instance_id}}/get-export-task-info`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type
  --instance_id
    required    string    path    Instance ID
  --task_id
    required    integer    query    Export task id
```

## Examples

```bash
hcloud DAS ShowHistoryTransactionExportTaskInfo --cli-profile=profileName --project_id=value --instance_id=value --task_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  task_id
    integer    Export task id
  instance_id
    string    Instance Id
  task_status
    integer    Task status
  start_time
    integer    Start time of export task
  end_time
    integer    End time of export task
  create_at
    integer    Creation time of export task
  export_line_num
    integer    The number of export record rows
  download_url
    string    Download link for the OBS export file
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "create_at": 1758522640172,
  "download_url": "https://obs.xx-xx-xx.myhuaweicloud.com:443/obs-test/innodbstatus_2154f176174041c68187401a968faa41in01_1758522650029.zip",
  "end_time": 1758522650338,
  "export_line_num": 204,
  "instance_id": "2154f176174041c68187401a968faa41in01",
  "start_time": 1758522650001,
  "task_id": 516,
  "task_status": 3
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

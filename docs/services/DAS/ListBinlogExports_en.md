# ListBinlogExports

Export binlog task list

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/connections/{{connection_id}}/binlog-parse/export-list`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --connection_id
    required    string    path    Connection ID
  --cur_page
    optional    integer    query    Current page number
  --per_page
    optional    integer    query    Number per page
```

## Examples

```bash
hcloud DAS ListBinlogExports --cli-profile=profileName --project_id=value --connection_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total count
  task_list.[N].task_id
    integer    Task ID
  task_list.[N].instance_id
    string    Instance ID
  task_list.[N].task_status
    integer    Task status.
  task_list.[N].start_time
    integer    Start time
  task_list.[N].end_time
    integer    End time
  task_list.[N].last_record_time
    integer    last record time
  task_list.[N].create_at
    integer    create at time
  task_list.[N].export_line_num
    integer    Exported rows
  task_list.[N].download_url
    string    download url
  task_list.[N].source_file_name
    string    binlog source file name
  task_list.[N].parse_task_id
    integer    Parsing task ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

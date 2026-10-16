# ListFullSqlExportTasks

Get full SQL Export task list

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/fullsql/get-export-task-list`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    query    Instance ID
  --page_no
    required    integer    query    Page number
  --page_size
    required    integer    query    Number of records per page
  --task_id
    optional    integer    query    Task ID
```

## Examples

1. Run `hcloud DAS ListFullSqlExportTasks --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ListFullSqlExportTasks --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "instance_id": "value",
    "page_no": 1,
    "page_size": 1,
    "task_id": 1
  }
}
```

```bash
hcloud DAS ListFullSqlExportTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Export task total count
  task_list.[N].task_id
    integer    Task ID
  task_list.[N].instance_id
    string    Instance ID
  task_list.[N].task_status
    integer    Task status
  task_list.[N].start_time
    integer    Export task start time
  task_list.[N].end_time
    integer    Export task end time
  task_list.[N].last_record_time
    integer    Time point of the last SQL execution
  task_list.[N].create_at
    integer    Export task creation time
  task_list.[N].export_line_num
    integer    Exported rows
  task_list.[N].download_url
    string    Export file download URL
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

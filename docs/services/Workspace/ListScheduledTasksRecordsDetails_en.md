# ListScheduledTasksRecordsDetails

Query details about scheduled task execution records.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/scheduled-tasks/{{task_id}}/records/{{record_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --record_id
    required    string    path    ID of a task execution record.
  --task_id
    required    string    path    Task ID.
  --limit
    required    integer    query    Number of records displayed on each page. The value ranges from 0 to 100.
  --offset
    required    integer    query    Start position for pagination query. The value starts from 0.
```

## Examples

1. Run `hcloud Workspace ListScheduledTasksRecordsDetails --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ListScheduledTasksRecordsDetails --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value",
    "record_id": "value",
    "task_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud Workspace ListScheduledTasksRecordsDetails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  tasks_records_details.[N].id
    string    Task execution record detail ID.
  tasks_records_details.[N].record_id
    string    Task execution record ID.
  tasks_records_details.[N].desktop_id
    string    Desktop ID.
  tasks_records_details.[N].desktop_name
    string    Desktop name.
  tasks_records_details.[N].exec_status
    string    Execution status.
  tasks_records_details.[N].exec_script_id
    string    ID of the script to be executed.
  tasks_records_details.[N].result_code
    string    Error code of the cause of failure or skip.
  tasks_records_details.[N].fail_reason
    string    Cause of failure or skip.
  tasks_records_details.[N].start_time
    string    Execution start time in yyyy-MM-dd HH:mm:ss.
  tasks_records_details.[N].end_time
    string    Execution end time in yyyy-MM-dd HH:mm:ss.
  tasks_records_details.[N].time_zone
    string    Time zone.
  total_count
    integer    Total number.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "tasks_records_details": [
    {
      "desktop_id": "2b31e-d520xxxx-xxebedb6-e57xxxxxx",
      "desktop_name": "desktop1",
      "end_time": "2022-12-31 09:00:00",
      "exec_script_id": "string",
      "exec_status": "SUCCESS",
      "fail_reason": "Task conflict",
      "id": "2b31e-d520xxxx-xxebedb6-e57xxxxxx",
      "record_id": "2b31e-d520xxxx-xxebedb6-e57xxxxxx",
      "result_code": "WKS.000x",
      "start_time": "2022-12-31 09:00:00",
      "time_zone": "Asia/Shanghai"
    }
  ],
  "total_count": 10
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

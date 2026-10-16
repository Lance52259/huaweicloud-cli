# ListTaskExecuteDetail

Queries executed subtasks of a scheduled task.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `GET /v1/{{project_id}}/schedule-task/{{execute_history_id}}/execute-detail`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --execute_history_id
    required    string    path    Unique ID of a scheduled task.
  --limit
    optional    integer    query    Number of records to be queried. The value ranges from 1 to 100. The default value is **10**.
  --offset
    optional    integer    query    Query offset. The default value is **0**.
```

## Examples

```bash
hcloud WorkspaceApp ListTaskExecuteDetail --cli-profile=profileName --project_id=value --execute_history_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total
  items.[N].id
    string    Primary key ID of the scheduled task execution record.
  items.[N].execute_id
    string    ID of the main task record.
  items.[N].server_id
    string    Specifies the server_id of the operation.
  items.[N].server_name
    string    Name of the host where the operation is performed.
  items.[N].status
    string    Job status
    * `WAITING` - Waiting
    * `RUNNING` - Running
    * `SUCCESS` - completed
    * `FAILED`: failure.
  items.[N].task_type
    string    Scheduled task type
    * `RESTART_SERVER` - Periodically restarts the server.
    * `START_SERVER` - Scheduled startup
    * `STOP_SERVER` - Scheduled shutdown
    * `REINSTALL_OS` - Scheduled OS reinstallation.
  items.[N].time_zone
    string    Time Zone.
  items.[N].begin_time
    string    Specifies the sub-task start time.
  items.[N].end_time
    string    End time of a sub-job.
  items.[N].result_code
    string    Error code of a failed task.
  items.[N].result_message
    string    Task failure cause.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 0,
  "items": [
    {
      "begin_time": "2022-03-07T10:40:43.858Z",
      "end_time": "2022-03-07T10:40:43.858Z",
      "execute_id": "62f48b59-0ebb-4b1e-ad35-f64948a0591b",
      "id": "62f48b59-0ebb-4b1e-ad35-f64948a0591b",
      "result_code": "WKS.00129901",
      "result_message": "The service is now unavailable to process the request.",
      "server_id": "62f48b59-0ebb-4b1e-ad35-f64948a0591b",
      "server_name": "APS-WKSAPP1",
      "status": "WAITING",
      "task_type": "RESTART_SERVER",
      "time_zone": "Asia/Shanghai"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

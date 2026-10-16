# ListTaskExecuteHistory

Queries scheduled task execution.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `GET /v1/{{project_id}}/schedule-task/{{task_id}}/execute-history`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --task_id
    required    string    path    Unique ID of a scheduled task.
  --limit
    optional    integer    query    Number of records to be queried. The value ranges from 1 to 100. The default value is **10**.
  --offset
    optional    integer    query    Query offset. The default value is **0**.
```

## Examples

```bash
hcloud WorkspaceApp ListTaskExecuteHistory --cli-profile=profileName --project_id=value --task_id=value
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
  items.[N].task_id
    string    Primary key ID of a scheduled task.
  items.[N].task_type
    string    Scheduled task type
    * `RESTART_SERVER` - Periodically restarts the server.
    * `START_SERVER` - Scheduled startup
    * `STOP_SERVER` - Scheduled shutdown
    * `REINSTALL_OS` - Scheduled OS reinstallation.
  items.[N].status
    string    Job status
    * `WAITING` - Waiting
    * `RUNNING` - Running
    * `SUCCESS` - completed
    * `FAILED`: failure.
  items.[N].scheduled_type
    string    Cycle Frequency
    * `FIXED_TIME` - Specified time
    * `DAY`: by day
    * `WEEK`: by week
    * `MONTH` - by month.
  items.[N].total_count
    integer    Total number of subtasks.
  items.[N].success_count
    integer    Number of successful subtasks.
  items.[N].failed_count
    integer    Number of Failed Subtasks.
  items.[N].excuting_count
    integer    Number of subtasks that are being executed.
  items.[N].time_zone
    string    Time zone.
  items.[N].begin_time
    string    Task start time.
  items.[N].end_time
    string    The task end time.
  items.[N].create_time
    string    Creation time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 0,
  "items": [
    {
      "begin_time": "2022-03-07T10:40:43.858Z",
      "create_time": "2022-03-07T10:40:43.858Z",
      "end_time": "2022-03-07T10:40:43.858Z",
      "excuting_count": 4,
      "failed_count": 4,
      "id": "62f48b59-0ebb-4b1e-ad35-f64948a0591b",
      "scheduled_type": "day",
      "status": "WAITING",
      "success_count": 5,
      "task_id": "62f48b59-0ebb-4b1e-ad35-f64948a0591b",
      "task_type": "RESTART_SERVER",
      "time_zone": "Asia/Shanghai",
      "total_count": 10
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

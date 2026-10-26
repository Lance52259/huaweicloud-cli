# ListScheduleTasks

Queries the name (fuzzy match).

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `GET /v1/{{project_id}}/schedule-task`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    Number of records to be queried. The value ranges from 1 to 100. The default value is **10**.
  --offset
    optional    integer    query    Query offset. The default value is **0**.
  --task_name
    optional    string    query    Scheduled task name.
  --task_type
    optional    string    query    Task type:
    **RESTART_SERVER**: Scheduled server restart.
    **START_SERVER**: Scheduled server startup.
    **STOP_SERVER**: Scheduled server shutdown.
    **REINSTALL_OS**: Scheduled OS reinstallation.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WorkspaceApp ListScheduleTasks --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp ListScheduleTasks --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "task_name": "value",
    "task_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WorkspaceApp ListScheduleTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total
  items.[N].id
    string    Primary key ID of a scheduled task.
  items.[N].task_name
    string    Task Name.
  items.[N].last_status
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
  items.[N].task_cron
    string    Scheduled task expression.
  items.[N].next_execution_time
    string    Next execution time.
  items.[N].schedule_task_policy.enforcement_enable
    boolean    Whether to enable force execution when a session exists. Options:
    **false**: disable
    **true**: enable
  items.[N].scheduled_type
    string    Cycle Frequency
    * `FIXED_TIME` - Specified time
    * `DAY`: by day
    * `WEEK`: by week
    * `MONTH` - by month.
  items.[N].day_interval
    integer    If the period is by day, the task is executed at an interval of *x* days.
  items.[N].week_list
    string    If the period is by week, the value ranges from 1 to 7. Multiple values are separated by commas (,), for example, 1,2,7.
  items.[N].month_list
    string    If the period is by month, the value ranges from 1 to 12. Multiple values are separated by commas (,), for example, 1,3,12.
  items.[N].date_list
    string    If the period is by month, the value ranges from 1 to 31 and L (indicating the last day of the current month). The values are separated by commas (,), for example, 1,2,28,L.
  items.[N].time_zone
    string    Time Zone.
  items.[N].scheduled_date
    string    If the period is specified, the value is a specified date in yyyy-MM-dd.
  items.[N].scheduled_time
    string    Specified execution time. The format is HH:mm:ss.
  items.[N].expire_time
    string    Expiration time.
  items.[N].description
    string    Task Description.
  items.[N].is_enable
    boolean    Indicates whether the function is enabled.
  items.[N].create_time
    string    Creation time.
  items.[N].update_time
    string    Update time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 0,
  "items": [
    {
      "create_time": "2022-03-07T10:40:43.858Z",
      "date_list": "1,2,28,L",
      "day_interval": 1,
      "description": "Used for power-on and power-off",
      "expire_time": "2022-03-07T10:40:43.858Z",
      "id": "62f48b59-0ebb-4b1e-ad35-f64948a0591b",
      "is_enable": false,
      "last_status": "WAITING",
      "month_list": "1,3,12",
      "next_execution_time": "2022-12-23 09:00:00",
      "schedule_task_policy": {
        "enforcement_enable": false
      },
      "scheduled_date": "2022-12-23",
      "scheduled_time": "09:00:00",
      "scheduled_type": "day",
      "task_cron": "*/10 * * * * ?",
      "task_name": "Scheduled Startup Task",
      "task_type": "RESTART_SERVER",
      "time_zone": "Asia/Shanghai",
      "update_time": "2024-12-25T12:49:02.230Z",
      "week_list": "1,2,7"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

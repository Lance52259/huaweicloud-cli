# UpdateScheduleTask

Modifies a scheduled task.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `PATCH /v1/{{project_id}}/schedule-task/{{task_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --task_id
    required    string    path    Unique ID of a scheduled task.
  --date_list
    optional    string    body    If the period is by month, the value ranges from 1 to 31 and L (indicating the last day of the current month). The values are separated by commas (,), for example, 1,2,28,L.
  --day_interval
    optional    integer    body    If the period is by day, the task is executed at an interval of *x* days.
  --description
    optional    string    body    Task Description.
  --expire_time
    optional    string    body    Expiration time.
  --is_enable
    optional    boolean    body    Enable Configuration
    true: yes
    false: disabled.
  --month_list
    optional    string    body    If the period is by month, the value ranges from 1 to 12. Multiple values are separated by commas (,), for example, 1,3,12.
  --schedule_task_policy.enforcement_enable
    optional    boolean    body    Whether to enable force execution when a session exists. Options:
    **false**: disable
    **true**: enable
  --scheduled_date
    optional    string    body    If the period is specified, the value is a specified date in yyyy-MM-dd.
  --scheduled_time
    optional    string    body    Specified execution time. The format is HH:mm:ss.
  --scheduled_type
    optional    string    body    Execution period type. The options are as follows:
    - FIXED_TIME: specified time.
    - DAY: by day.
    - WEEK: by week.
    - MONTH: by month.
  --scheduled_type
    optional    string    body    Cycle Frequency
    * `FIXED_TIME` - Specified time
    * `DAY`: by day
    * `WEEK`: by week
    * `MONTH` - by month.
  --target_infos.[N].target_id
    optional    string    body    Specifies the object ID.
  --target_infos.[N].target_name
    optional    string    body    Object name.
  --target_infos.[N].target_type
    optional    string    body    Scheduled task object type
    * `SERVER` - Server
    * `SERVER_GROUP` - Server group.
  --task_name
    optional    string    body    Task name, which must meet the following requirements:
    1. The value consists of uppercase letters, lowercase letters, digits, underscores (_), and hyphens (-), and cannot contain spaces.
    2. The value contains 1 to 64 characters.
  --task_type
    optional    string    body    Scheduled task type
    * `RESTART_SERVER` - Periodically restarts the server.
    * `START_SERVER` - Scheduled startup
    * `STOP_SERVER` - Scheduled shutdown
    * `REINSTALL_OS` - Scheduled OS reinstallation.
  --time_zone
    optional    string    body    Time zone.
  --week_list
    optional    string    body    If the period is by week, the value ranges from 1 to 7. Multiple values are separated by commas (,), for example, 1,2,7.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WorkspaceApp UpdateScheduleTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp UpdateScheduleTask --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "date_list": "1,2,28,L",
    "day_interval": 1,
    "description": "Used for power-on and power-off",
    "expire_time": "2022-03-07T10:40:43.858Z",
    "is_enable": true,
    "month_list": "1,3,12",
    "schedule_task_policy": {
      "enforcement_enable": false
    },
    "scheduled_date": "2022-12-23",
    "scheduled_time": "09:00:00",
    "scheduled_type": "day",
    "target_infos": [
      {
        "target_id": "",
        "target_name": "Test desktop",
        "target_type": "SERVER"
      }
    ],
    "task_name": "Scheduled Startup Task",
    "task_type": "RESTART_SERVER",
    "time_zone": "Asia/Shanghai",
    "week_list": "1,2,7"
  },
  "path": {
    "project_id": "value",
    "task_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WorkspaceApp UpdateScheduleTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Primary key ID of a scheduled task.
  task_name
    string    Task Name.
  last_status
    string    Job status
    * `WAITING` - Waiting
    * `RUNNING` - Running
    * `SUCCESS` - completed
    * `FAILED`: failure.
  task_type
    string    Scheduled task type
    * `RESTART_SERVER` - Periodically restarts the server.
    * `START_SERVER` - Scheduled startup
    * `STOP_SERVER` - Scheduled shutdown
    * `REINSTALL_OS` - Scheduled OS reinstallation.
  task_cron
    string    Scheduled task expression.
  next_execution_time
    string    Next execution time.
  schedule_task_policy.enforcement_enable
    boolean    Whether to enable force execution when a session exists. Options:
    **false**: disable
    **true**: enable
  scheduled_type
    string    Cycle Frequency
    * `FIXED_TIME` - Specified time
    * `DAY`: by day
    * `WEEK`: by week
    * `MONTH` - by month.
  day_interval
    integer    If the period is by day, the task is executed at an interval of *x* days.
  week_list
    string    If the period is by week, the value ranges from 1 to 7. Multiple values are separated by commas (,), for example, 1,2,7.
  month_list
    string    If the period is by month, the value ranges from 1 to 12. Multiple values are separated by commas (,), for example, 1,3,12.
  date_list
    string    If the period is by month, the value ranges from 1 to 31 and L (indicating the last day of the current month). The values are separated by commas (,), for example, 1,2,28,L.
  time_zone
    string    Time Zone.
  scheduled_date
    string    If the period is specified, the value is a specified date in yyyy-MM-dd.
  scheduled_time
    string    Specified execution time. The format is HH:mm:ss.
  expire_time
    string    Expiration time.
  description
    string    Task Description.
  is_enable
    boolean    Indicates whether the function is enabled.
  create_time
    string    Creation time.
  update_time
    string    Update time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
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
  "update_time": "2024-12-25T12:38:27.942Z",
  "week_list": "1,2,7"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

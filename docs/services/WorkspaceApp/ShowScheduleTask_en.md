# ShowScheduleTask

Queries details about a specified scheduled task.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `GET /v1/{{project_id}}/schedule-task/{{task_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --task_id
    required    string    path    Unique ID of a scheduled task.
```

## Examples

```bash
hcloud WorkspaceApp ShowScheduleTask --cli-profile=profileName --project_id=value --task_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Task ID.
  task_type
    string    Scheduled task type
    * `RESTART_SERVER` - Periodically restarts the server.
    * `START_SERVER` - Scheduled startup
    * `STOP_SERVER` - Scheduled shutdown
    * `REINSTALL_OS` - Scheduled OS reinstallation.
  task_name
    string    Task name.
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
    string    Time zone.
  scheduled_date
    string    If the period is specified, the value is a specified date in yyyy-MM-dd.
  scheduled_time
    string    Specified execution time. The format is HH:mm:ss.
  expire_time
    string    Expiration time. The format is yyyy-MM-ddTHH:mm:ssZ (example: 2016-06-28T00:00:00Z).
  description
    string    Description.
  target_infos.[N].target_type
    string    Scheduled task object type
    * `SERVER` - Server
    * `SERVER_GROUP` - Server group.
  target_infos.[N].target_id
    string    Specifies the object ID.
  target_infos.[N].target_name
    string    Object name.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "date_list": "1,2,28,L",
  "day_interval": 1,
  "description": "One description.",
  "expire_time": "2022-03-07T10:40:43.858Z",
  "id": "2b31e-d520xxxx-xxebedb6-e57xxxxxx",
  "month_list": "1,3,12",
  "schedule_task_policy": {
    "enforcement_enable": false
  },
  "scheduled_date": "2022-12-23",
  "scheduled_time": "09:00:00",
  "scheduled_type": "day",
  "target_infos": [
    {
      "target_id": [
        "3f791197-d166-4c8e-81e4-38c40ffc1989"
      ],
      "target_name": "Test desktop",
      "target_type": "SERVER"
    }
  ],
  "task_name": "Test Tasks",
  "task_type": "RESTART_SERVER",
  "time_zone": "Asia/Shanghai",
  "week_list": "1,2,7"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# UpdateScheduledTasks

Modify a scheduled task.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/scheduled-tasks/{{task_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --task_id
    required    string    path    Task ID.
  --apply_object_update_type
    optional    string    body    Application object update type. **FULL_COVERAGE**: full coverage; **CLEAR_ALL**: clearing all.
  --apply_objects.[N].object_id
    optional    string    body    Object ID.
  --apply_objects.[N].object_name
    optional    string    body    Object name.
  --apply_objects.[N].object_type
    optional    string    body    Object type. Options:
    - **DESKTOP**: desktop
    - **DESKTOP_POOL**: desktop pool
    - **ALL_DESKTOPS**: all desktops
    - **DESKTOP_TAG**: desktop tag
  --date_list
    optional    string    body    If the period is by month, the value ranges from 1 to 31 and L (indicating the last day of the current month). The values are separated by commas (,), for example, 1,2,28,L.
  --day_interval
    optional    integer    body    If the period is by day, the task is executed at an interval of *x* days.
  --description
    optional    string    body    Description.
  --enable
    optional    boolean    body    Enabled or not.
  --expire_time
    optional    string    body    Expiration time in yyyy-MM-dd HH:mm:ss.
  --extra_params
    optional    string    body    Extended parameter in JSON format.
  --force_execute
    optional    boolean    body    Whether to force execute the task.
  --gray_count
    optional    integer    body    Number of gray objects. The priority is higher than that of gray_desktop_ids. Only script execution is supported.
  --gray_desktop_ids.[N]
    optional    array<string>    body    Specifies the desktop ID list for gray execution. The priority of this parameter is lower than that of gray_count. Only script execution is supported.
  --gray_fail_threshold
    optional    integer    body    Gray failure threshold. When the number of gray execution failures reaches the value of this parameter, the next batch of tasks are not executed. Only script execution is supported.
  --is_gray
    optional    boolean    body    Indicates whether a task is executed in gray mode, which is used by remote scripts.
  --life_cycle_exec_period
    optional    integer    body    Execution period of a triggered task, in minutes. The minimum value is 1 minute, and the maximum value is 10,080 minutes (7 days).
  --life_cycle_type
    optional    string    body    Triggering condition. The value can be **POST_CREATE_DESKTOP_SUCCESS** (after the desktop is created), **POST_REBUILD_DESKTOP_SUCCESS** (after the desktop is rebuilt), **POST_REATTACH_DESKTOP_SUCCESS** (after the desktop assignment task for triggering the rebuilding is successfully executed), or **POST_DESKTOP_DISCONNECTED** (after the desktop is disconnected).
  --month_list
    optional    string    body    If the period is by month, the value ranges from 1 to 12. Multiple values are separated by commas (,), for example, 1,3,12.
  --priority
    optional    integer    body    Specifies the rule priority. This parameter is used for triggered tasks.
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
    - LIFE_CYCLE: The event is triggered in a specified scenario.
  --task_name
    optional    string    body    Task name.
  --time_zone
    optional    string    body    Time zone.
  --wait_time
    optional    integer    body    Waiting duration after a triggered task is triggered.
  --week_list
    optional    string    body    When this parameter is set to **WEEK**, the value ranges from 1 to 7, corresponding to Sunday to Saturday, respectively. The values are separated by commas (,), for example, 1,2,7.
```

## Examples

1. Run `hcloud Workspace UpdateScheduledTasks --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace UpdateScheduledTasks --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "apply_object_update_type": "value",
    "apply_objects": [
      {
        "object_id": "value",
        "object_name": "value",
        "object_type": "value"
      }
    ],
    "date_list": "value",
    "day_interval": 1,
    "description": "value",
    "enable": true,
    "expire_time": "value",
    "extra_params": "value",
    "force_execute": true,
    "gray_count": 1,
    "gray_desktop_ids": [
      {}
    ],
    "gray_fail_threshold": 1,
    "is_gray": true,
    "life_cycle_exec_period": 1,
    "life_cycle_type": "value",
    "month_list": "value",
    "priority": 1,
    "scheduled_date": "value",
    "scheduled_time": "value",
    "scheduled_type": "value",
    "task_name": "value",
    "time_zone": "value",
    "wait_time": 1,
    "week_list": "value"
  },
  "path": {
    "project_id": "value",
    "task_id": "value"
  }
}
```

```bash
hcloud Workspace UpdateScheduledTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

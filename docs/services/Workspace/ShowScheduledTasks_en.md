# ShowScheduledTasks

Query details about a scheduled task.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/scheduled-tasks/{{task_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --task_id
    required    string    path    Task ID.
```

## Examples

```bash
hcloud Workspace ShowScheduledTasks --cli-profile=profileName --project_id=value --task_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Task ID.
  task_type
    string    Task type START: start; STOP: stop; REBOOT: restart; HIBERNATE: hibernate; REBUILD: rebuild the system disk; EXECUTE_SCRIPT: execute the script. If scheduled_type is set to LIFE_CYCLE, START and REBUILD are not supported.
  task_name
    string    Task name.
  force_execute
    boolean    Indicates whether to forcibly execute the task.
  scheduled_type
    string    Execution period type. FIXED_TIME: specified time; DAY: by day; WEEK: by week; MONTH: by month; LIFE_CYCLE: triggered in a specified scenario.
  life_cycle_type
    string    Triggering scenario type. This parameter is valid only when scheduled_type is set to LIFE_CYCLE. POST_CREATE_DESKTOP_SUCCESS: After the desktop is successfully created. POST_REBUILD_DESKTOP_SUCCESS: After the desktop is successfully rebuilt. POST_REATTACH_DESKTOP_SUCCESS: After the user assignment task for triggering the rebuilding is successful.
  life_cycle_exec_period
    integer    Execution period of a triggered task, in minutes. The minimum value is 1 minute, and the maximum value is 10,080 minutes (7 days). The default value is 1,440 minutes (1 day).
  day_interval
    integer    If the period is by day, the task is executed at an interval of *x* days.
  week_list
    string    When this parameter is set to **WEEK**, the value ranges from 1 to 7, corresponding to Sunday to Saturday, respectively. The values are separated by commas (,), for example, 1,2,7.
  month_list
    string    If the period is by month, the value ranges from 1 to 12. Multiple values are separated by commas (,), for example, 1,3,12.
  date_list
    string    If the period is by month, the value ranges from 1 to 31 and L (indicating the last day of the current month). The values are separated by commas (,), for example, 1,2,28,L.
  scheduled_date
    string    If the period is specified, the value is a specified date in yyyy-MM-dd.
  scheduled_time
    string    Specified execution time. The format is HH:mm:ss.
  expire_time
    string    Expiration time in yyyy-MM-dd HH:mm:ss.
  description
    string    Description.
  extra_params
    string    Extended parameter in JSON format.
  apply_objects.[N].object_id
    string    Object ID.
  apply_objects.[N].object_type
    string    Object type. Options:
    - **DESKTOP**: desktop
    - **DESKTOP_POOL**: desktop pool
    - **ALL_DESKTOPS**: all desktops
    - **DESKTOP_TAG**: desktop tag
  apply_objects.[N].object_name
    string    Object name.
  gray_count
    integer    Number of objects for grayscale release. This parameter takes precedence over **gray_desktop_ids**.
  gray_desktop_ids.[N]
    array<string>    IDs of the desktops for grayscale release. **gray_count** takes precedence over this parameter.
  gray_fail_threshold
    integer    Grayscale release failure threshold. When the number of grayscale release failures reaches the value of this parameter, the next batch of tasks will not be executed.
  time_zone
    string    Time zone.
  wait_time
    integer    Waiting duration after a triggered task is triggered.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "apply_objects": [
    {
      "object_id": "2b31e-d520xxxx-xxebedb6-e57xxxxxx",
      "object_name": "Test desktop",
      "object_type": "DESKTOP"
    }
  ],
  "date_list": "1,2,28,L",
  "day_interval": 1,
  "description": "A description.",
  "expire_time": "2022-12-31 09:00:00",
  "extra_params": "{ \"notify_message\": \"Test\" }",
  "force_execute": true,
  "gray_count": 0,
  "gray_desktop_ids": [
    "string"
  ],
  "gray_fail_threshold": 0,
  "id": "2b31e-d520xxxx-xxebedb6-e57xxxxxx",
  "life_cycle_type": "string",
  "month_list": "1,3,12",
  "scheduled_date": "2022-12-23",
  "scheduled_time": "09:00:00",
  "scheduled_type": "FIXED_TIME",
  "task_name": "Test task",
  "task_type": "START",
  "time_zone": "GMT+8",
  "wait_time": 0,
  "week_list": "1,2,7"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

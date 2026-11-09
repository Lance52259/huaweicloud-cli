# CreateScheduledTasks

Creates a scheduled task.
To use this function, you need to authorize the cloud service by calling the API for enabling the agency function.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/scheduled-tasks`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --task_name
    required    string    body    Task name.
  --task_type
    required    string    body    Task type. Options:
    - **START**: starting a desktop
    - **STOP**: stopping a desktop
    - **REBOOT**: restarting a desktop
    - **HIBERNATE**: hibernating a desktop
    - **REBUILD**: recomposing the system disk
    - **EXECUTE_SCRIPT**: executing a script
    - **CREATE_SNAPSHOT**: creating a snapshot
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
  --expire_time
    optional    string    body    Expiration time in yyyy-MM-dd HH:mm:ss.
  --extra_params
    optional    string    body    Extended parameter in JSON format.
  --force_execute
    optional    boolean    body    Whether to forcibly execute the task. The value **true** indicates that the task is forcibly executed, and the value **false** indicates that the task is not forcibly executed.
  --gray_count
    optional    integer    body    Number of gray objects. The priority is higher than that of gray_desktop_ids. Only script execution is supported.
  --gray_desktop_ids.[N]
    optional    array<string>    body    Specifies the desktop ID list for gray execution. The priority of this parameter is lower than that of gray_count. Only script execution is supported.
  --gray_fail_threshold
    optional    integer    body    Gray failure threshold. When the number of gray execution failures reaches the value of this parameter, the next batch of tasks are not executed. Only script execution is supported.
  --life_cycle_exec_period
    optional    integer    body    Execution period of a triggered task, in minutes. The minimum value is 1 minute, and the maximum value is 10,080 minutes (7 days). The default value is 1,440 minutes (1 day).
  --life_cycle_type
    optional    string    body    Triggering condition. The value can be **POST_CREATE_DESKTOP_SUCCESS** (after the desktop is created), **POST_REBUILD_DESKTOP_SUCCESS** (after the desktop is rebuilt), **POST_REATTACH_DESKTOP_SUCCESS** (after the desktop assignment task for triggering the rebuilding is successfully executed), or **POST_DESKTOP_DISCONNECTED** (after the desktop is disconnected).
  --month_list
    optional    string    body    If the period is by month, the value ranges from 1 to 12. Multiple values are separated by commas (,), for example, 1,3,12.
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
  --time_zone
    optional    string    body    Time zone.
  --wait_time
    optional    integer    body    Waiting duration after a triggered task is triggered.
  --week_list
    optional    string    body    When this parameter is set to **WEEK**, the value ranges from 1 to 7, corresponding to Sunday to Saturday, respectively. The values are separated by commas (,), for example, 1,2,7.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace CreateScheduledTasks --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace CreateScheduledTasks --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "apply_objects": [
      {
        "object_id": "2b31e-d520xxxx-xxebedb6-e57xxxxxx",
        "object_name": "Test Desktops",
        "object_type": "DESKTOP"
      }
    ],
    "date_list": "1,2,28,L",
    "day_interval": 1,
    "description": "A description.",
    "expire_time": "2022-12-31 09:00:00",
    "extra_params": "{ \"notify_message\": \"Test\" }",
    "force_execute": false,
    "gray_count": 0,
    "gray_desktop_ids": [
      {}
    ],
    "gray_fail_threshold": 0,
    "life_cycle_exec_period": 1440,
    "life_cycle_type": "string",
    "month_list": "1,3,12",
    "scheduled_date": "2022-12-23",
    "scheduled_time": "09:00:00",
    "scheduled_type": "FIXED_TIME",
    "task_name": "Test task.",
    "task_type": "START",
    "time_zone": "Asia/Shanghai",
    "wait_time": 0,
    "week_list": "1,2,7"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace CreateScheduledTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  task_id
    string    Task ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "task_id": "2b31e-d520xxxx-xxebedb6-e57xxxxxx"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

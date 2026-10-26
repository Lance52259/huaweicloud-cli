# ListScheduledTasks

Query scheduled tasks.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/scheduled-tasks`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    required    integer    query    Specifies the number of records displayed on each page. The value ranges from 0 to 50.
  --offset
    required    integer    query    Start position for pagination query. The value starts from 0.
  --last_status
    optional    string    query    Latest execution status. SUCCESS: successful; SKIP: skip; FAIL: failed.
  --life_cycle_type
    optional    string    query    Triggering condition type. The value can be **POST_CREATE_DESKTOP_SUCCESS** (after the desktop is created), **POST_REBUILD_DESKTOP_SUCCESS** (after the desktop is rebuilt), **POST_REATTACH_DESKTOP_SUCCESS** (after the desktop assignment task for triggering the rebuilding is successfully executed), or **POST_DESKTOP_DISCONNECTED** (after the desktop is disconnected).
  --scheduled_type
    optional    string    query    Execution period type. FIXED_TIME: specified time; DAY: by day; WEEK: by week; MONTH: by month; LIFE_CYCLE: triggered. Triggered tasks are returned only when LIFE_CYCLE is specified.
  --task_name
    optional    string    query    Task name.
  --task_type
    optional    string    query    Task type. The value can be **START** (starting a desktop), **STOP** (stopping a desktop), **REBOOT** (restarting a desktop), **HIBERNATE** (hibernating a desktop), **REBUILD** (recomposing the system disk), **EXECUTE_SCRIPT** (executing a script), or **CREATE_SNAPSHOT** (creating a snapshot).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ListScheduledTasks --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ListScheduledTasks --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "last_status": "value",
    "life_cycle_type": "value",
    "limit": 1,
    "offset": 1,
    "scheduled_type": "value",
    "task_name": "value",
    "task_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace ListScheduledTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  scheduled_tasks.[N].id
    string    Task ID.
  scheduled_tasks.[N].task_name
    string    Task name.
  scheduled_tasks.[N].task_type
    string    Task type. The value can be **START** (starting a desktop), **STOP** (stopping a desktop), **REBOOT** (restarting a desktop), **HIBERNATE** (hibernating a desktop), **REBUILD** (recomposing the system disk), **EXECUTE_SCRIPT** (executing a script), **CREATE_SNAPSHOT** (creating a snapshot), or **DELETE_BLACK_ECS** (deleting a desktop).
  scheduled_tasks.[N].scheduled_type
    string    Execution interval. FIXED_TIME: specified time. DAY: by day. WEEK: by week. MONTH: by month.
  scheduled_tasks.[N].life_cycle_type
    string    Triggering scenario type.
  scheduled_tasks.[N].life_cycle_exec_period
    integer    Execution period of a triggered task, in minutes. The minimum value is 1 minute, and the maximum value is 10,080 minutes (7 days). The default value is 1,440 minutes (1 day).
  scheduled_tasks.[N].last_status
    string    Latest execution status. SUCCESS: successful; SKIP: skip; FAIL: failed.
  scheduled_tasks.[N].next_execution_time
    string    Next execution time. The format is yyyy-MM-dd HH:mm:ss.
  scheduled_tasks.[N].expire_time
    string    Expiration time in yyyy-MM-dd HH:mm:ss.
  scheduled_tasks.[N].enable
    boolean    Indicates whether to enable the function.
  scheduled_tasks.[N].description
    string    Description.
  scheduled_tasks.[N].priority
    integer    Specifies the rule priority. This parameter is used for triggered tasks.
  scheduled_tasks.[N].time_zone
    string    Time zone.
  scheduled_tasks.[N].wait_time
    integer    Waiting duration after a triggered task is triggered.
  scheduled_tasks.[N].extra_params
    string    Extended parameter in JSON format.
  total_count
    integer    Total number.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "scheduled_tasks": [
    {
      "description": "A description.",
      "enable": true,
      "id": "2b31e-d520xxxx-xxebedb6-e57xxxxxx",
      "last_status": "SUCCESS",
      "life_cycle_type": "string",
      "next_execution_time": "2022-12-23 09:00:00",
      "priority": 0,
      "scheduled_type": "FIXED_TIME",
      "task_name": "Test task",
      "task_type": "START",
      "time_zone": "string",
      "wait_time": 0
    }
  ],
  "total_count": 10
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# ListScheduledTasksRecords

Query the execution records of a scheduled task.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/scheduled-tasks/{{task_id}}/records`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --task_id
    required    string    path    Task ID.
  --limit
    optional    integer    query    Limits the quantity of returned desktops in pagination query. The value ranges from 0 to 100. The default value is **10**.
  --offset
    optional    integer    query    Where the pagination query starts. The value starts from **0**.
```

## Examples

```bash
hcloud Workspace ListScheduledTasksRecords --cli-profile=profileName --project_id=value --task_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  tasks_records.[N].id
    string    Task execution record ID.
  tasks_records.[N].start_time
    string    Execution time in yyyy-MM-dd HH:mm:ss.
  tasks_records.[N].task_type
    string    Task type. START: start; STOP: stop; REBOOT: restart; HIBERNATE: hibernate; REBUILD: recompose the system disk.
  tasks_records.[N].scheduled_type
    string    Execution period type. FIXED_TIME: specified time. DAY: by day. WEEK: by week. MONTH: by month.
  tasks_records.[N].life_cycle_type
    string    Triggering scenario type.
  tasks_records.[N].status
    string    Execution status.
  tasks_records.[N].success_num
    integer    Number of successful desktops.
  tasks_records.[N].failed_num
    integer    Specifies the number of failed desktops.
  tasks_records.[N].skip_num
    integer    Number of skipped desktops.
  tasks_records.[N].time_zone
    string    Time zone.
  tasks_records.[N].execute_task_id
    string    ID of the scheduled task to be executed. This parameter is returned only when the scheduled script is executed.
  tasks_records.[N].execute_object_type
    string    Object type of the scheduled task to be executed. This parameter is returned only when the scheduled script is executed.
  tasks_records.[N].expire_time
    string    Expiration time in yyyy-MM-dd HH:mm:ss.
  tasks_records.[N].extra_params
    string    Extended parameter in JSON format.
  total_count
    integer    Total number.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "tasks_records": [
    {
      "execute_object_type": "string",
      "execute_task_id": "string",
      "failed_num": 1,
      "id": "2b31e-d520xxxx-xxebedb6-e57xxxxxx",
      "scheduled_type": "FIXED_TIME",
      "skip_num": 1,
      "start_time": "2022-12-31 09:00:00",
      "status": "SUCCESS",
      "success_num": 1,
      "task_type": "START",
      "time_zone": "Asia/Shanghai"
    }
  ],
  "total_count": 10
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

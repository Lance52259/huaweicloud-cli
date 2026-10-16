# ShowUpgradeTaskDetail

Queries details about an upgrade task by task ID.
- The information includes the scheduled configuration, execution policy, grayscale configuration, and application objects.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/upgrade-task/{{task_id}}`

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
hcloud Workspace ShowUpgradeTaskDetail --cli-profile=profileName --project_id=value --task_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Task ID.
  project_id
    string    ID
  task_name
    string    Task name.
  task_type
    integer    Task type. The value can be **0** (cloud desktop), **1** (application server), or **2** (image).
  scheduled_type
    string    Execution period type. The value can be **FIXED_TIME** (specified time), **DAY** (by day), **WEEK** (by week), or **MONTH** (by month).
  timezone
    string    Time zone.
  week_list
    string    If the period is by week, the value ranges from 1 to 7. Multiple values are separated by commas (,), for example, **1,2,7**.
  month_list
    string    If the period is by month, the value ranges from 1 to 12, separated by commas (,).
  date_list
    string    If the period is by month, the value ranges from 1 to 31 and can be **L** (indicating the last day of the current month).
  day_interval
    integer    Number of days to skip.
  scheduled_date
    string    If the period is by specified time, the value indicates the specified date.
  scheduled_time
    string    Specified execution time.
  cron_expression
    string    Cron expression.
  last_execute_status
    string    Latest execution status. The value can be **SUCCESS**, **FAILED**, **RUNNING**, or **WAITING**.
  last_execute_time
    string    Last execution time.
  next_execute_time
    string    Next execution time.
  is_enable
    integer    Enabling status. The value can be **0** (disabled) or **1** (enabled).
  is_force_execute
    integer    Whether to forcibly upgrade the version. The value can be **0** (no) or **1** (yes).
  min_version
    string    Upgrade is required if the version is earlier than this version.
  target_version
    string    Target version.
  expire_enable
    integer    Whether to enable the expiration time. The value can be **0** (no) or **1** (yes).
  expire_time
    string    Expiration time.
  is_notify
    integer    Whether to send a notification. The value can be **0** (no) or **1** (yes).
  extra_params
    string    Extended parameter (in JSON format).
  execute_strategy
    integer    Execution policy. The value can be **0** (full delivery) or **1** (grayscale delivery).
  grayscale_rule
    integer    Grayscale rule. The value can be **0** (determined) or **1** (random). This parameter is used when **execute_strategy** is set to **1**.
  gray_object_ids
    string    Grayscale object ID list.
  random_first_batch_count
    integer    Random number for the first batch execution.
  gray_fail_threshold
    integer    First-batch execution failure threshold.
  scheduled_end_time
    string    End time of the time window.
  description
    string    Task description.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "cron_expression": "0 2 * * *",
  "date_list": "1,15,L",
  "day_interval": 1,
  "description": "Desktop upgrade is performed at 02:00 every day.",
  "execute_strategy": 0,
  "expire_enable": 1,
  "expire_time": "2026-12-31 23:59:59",
  "extra_params": "{}",
  "gray_fail_threshold": 10,
  "gray_object_ids": "sid-001,sid-002,sid-003",
  "grayscale_rule": 0,
  "id": "task-001",
  "is_enable": 1,
  "is_force_execute": 1,
  "is_notify": 1,
  "last_execute_status": "SUCCESS",
  "last_execute_time": "2026-05-08T02:00:00Z",
  "min_version": "23.0.0",
  "month_list": "1,6,12",
  "next_execute_time": "2026-05-09T02:00:00Z",
  "project_id": "project-001",
  "random_first_batch_count": 100,
  "scheduled_date": "2026-05-01",
  "scheduled_end_time": "12:00:00",
  "scheduled_time": "02:00",
  "scheduled_type": "DAY",
  "target_version": "24.6.3",
  "task_name": "Daily Desktop Upgrade Task",
  "task_type": 0,
  "timezone": "Asia/Shanghai",
  "week_list": "1,2,7"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

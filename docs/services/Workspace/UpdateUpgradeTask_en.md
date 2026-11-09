# UpdateUpgradeTask

Modifies the configuration of an upgrade task.
- Only the transferred fields are updated. The fields that are not transferred remain unchanged.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/upgrade-task/{{task_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --task_id
    required    string    path    Task ID.
  --apply_objects.[N].object_id
    optional    string    body    Object ID. The value can be **null** when **object_type** is set to **ALL_DESKTOPS**, **ALL_USERS**, or **ALL_IMAGES**.
  --apply_objects.[N].object_type
    optional    string    body    Application object type. The value can be **DESKTOP** (single desktop), **ALL_DESKTOPS** (all desktops), **DESKTOP_POOL** (desktop pool), **DESKTOP_TAG** (desktop tag), **ALL_USERS** (all users), **USER** (single user), **USER_GROUP** (user group), **ALL_IMAGES** (all images), **APPLICATION_SERVER** (application server), or **APPLICATION_SERVER_GROUP** (application server group).
  --date_list
    optional    string    body    If the period is by month, the value ranges from 1 to 31 and can be **L** (indicating the last day of the current month).
  --day_interval
    optional    integer    body    Number of days to skip.
  --description
    optional    string    body    Task description.
  --execute_strategy
    optional    integer    body    Execution policy. The value can be **0** (full delivery) or **1** (grayscale delivery).
  --expire_enable
    optional    integer    body    Whether to enable the expiration time. The value can be **0** (no) or **1** (yes).
  --expire_time
    optional    string    body    Expiration time.
  --extra_params
    optional    string    body    Extended parameter (in JSON format).
  --gray_fail_threshold
    optional    integer    body    First-batch execution failure threshold.
  --gray_object_ids
    optional    string    body    Grayscale object ID list (in JSON array format).
  --grayscale_rule
    optional    integer    body    Grayscale rule. The value can be **0** (determined) or **1** (random). This parameter is used when **execute_strategy** is set to **1**.
  --is_enable
    optional    integer    body    Enabling status. The value can be **0** (disabled) or **1** (enabled).
  --is_force_execute
    optional    integer    body    Whether to forcibly upgrade the version. The value can be **0** (no) or **1** (yes).
  --is_notify
    optional    integer    body    Whether to send a notification. The value can be **0** (no) or **1** (yes).
  --min_version
    optional    string    body    Upgrade is required if the version is earlier than this version.
  --month_list
    optional    string    body    If the period is by month, the value ranges from 1 to 12, separated by commas (,).
  --random_first_batch_count
    optional    integer    body    Random number for the first batch execution.
  --scheduled_date
    optional    string    body    If the period is by specified time, the value indicates the specified date.
  --scheduled_end_time
    optional    string    body    End time of the time window.
  --scheduled_time
    optional    string    body    Specified execution time.
  --scheduled_type
    optional    string    body    Execution period type. The value can be **FIXED_TIME** (specified time), **DAY** (by day), **WEEK** (by week), or **MONTH** (by month).
  --target_version
    optional    string    body    Target version.
  --task_name
    optional    string    body    Task name.
  --timezone
    optional    string    body    Time zone.
  --week_list
    optional    string    body    If the period is by week, the value ranges from 1 to 7. Multiple values are separated by commas (,), for example, **1,2,7**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace UpdateUpgradeTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace UpdateUpgradeTask --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "apply_objects": [
      {
        "object_id": "string",
        "object_type": "DESKTOP"
      }
    ],
    "date_list": "string",
    "day_interval": 0,
    "description": "string",
    "execute_strategy": 0,
    "expire_enable": 0,
    "expire_time": "string",
    "extra_params": "string",
    "gray_fail_threshold": 0,
    "gray_object_ids": "string",
    "grayscale_rule": 0,
    "is_enable": 0,
    "is_force_execute": 0,
    "is_notify": 0,
    "min_version": "string",
    "month_list": "string",
    "random_first_batch_count": 0,
    "scheduled_date": "string",
    "scheduled_end_time": "string",
    "scheduled_time": "string",
    "scheduled_type": "FIXED_TIME",
    "target_version": "string",
    "task_name": "string",
    "timezone": "string",
    "week_list": "string"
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
hcloud Workspace UpdateUpgradeTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  
    object    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

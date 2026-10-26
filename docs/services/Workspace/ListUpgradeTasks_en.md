# ListUpgradeTasks

Lists upgrade tasks by page.
- You can query tasks by task name (fuzzy match), task type, execution period type, enabling status, and last execution status.
- By default, tasks are sorted in descending order of creation time.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/upgrade-tasks`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --is_enable
    optional    integer    query    Enabling status. The value can be **0** (disabled) or **1** (enabled).
  --last_execute_status
    optional    string    query    Last execution status.
  --limit
    optional    integer    query    Number of records on each page. The default value is **10**, and the maximum value is **100**.
  --offset
    optional    integer    query    Offset. The default value is **0**.
  --scheduled_type
    optional    string    query    Execution period type. The value can be **FIXED_TIME** (specified time), **DAY** (by day), **WEEK** (by week), or **MONTH** (by month).
  --task_id
    optional    string    query    Task ID.
  --task_name
    optional    string    query    Task name. Fuzzy search is supported.
  --task_type
    optional    integer    query    Task type. The value can be **0** (cloud desktop), **1** (application server), or **2** (image).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ListUpgradeTasks --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ListUpgradeTasks --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "is_enable": 1,
    "last_execute_status": "value",
    "limit": 1,
    "offset": 1,
    "scheduled_type": "value",
    "task_id": "value",
    "task_name": "value",
    "task_type": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace ListUpgradeTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total quantity.
  tasks.[N].id
    string    Task ID.
  tasks.[N].task_name
    string    Task name.
  tasks.[N].task_type
    integer    Task type. The value can be **0** (cloud desktop), **1** (application server), or **2** (image).
  tasks.[N].scheduled_type
    string    Execution period type. The value can be **FIXED_TIME** (specified time), **DAY** (by day), **WEEK** (by week), or **MONTH** (by month).
  tasks.[N].timezone
    string    Time zone.
  tasks.[N].last_execute_status
    string    Latest execution status. The value can be **SUCCESS**, **FAILED**, **RUNNING**, or **WAITING**.
  tasks.[N].next_execute_time
    string    Next execution time.
  tasks.[N].is_enable
    integer    Enabling status. The value can be **0** (disabled) or **1** (enabled).
  tasks.[N].target_version
    string    Target version.
  tasks.[N].execute_strategy
    integer    Execution policy. The value can be **0** (full delivery) or **1** (grayscale delivery).
  tasks.[N].description
    string    Task description.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "tasks": [
    {
      "description": "Desktop upgrade is performed at 02:00 every day.",
      "execute_strategy": 0,
      "id": "task-001",
      "is_enable": 1,
      "last_execute_status": "SUCCESS",
      "next_execute_time": "2026-05-09T02:00:00Z",
      "scheduled_type": "DAY",
      "target_version": "24.6.3",
      "task_name": "Daily Desktop Upgrade Task",
      "task_type": 0,
      "timezone": "Asia/Shanghai"
    }
  ],
  "total": 100
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

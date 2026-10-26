# ShowDesktopPoolsScriptExecTasks

Desktop pool script execution task list.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/desktop-pools/script-execution-tasks/detail`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --desktop_pool_id
    optional    string    query    Desktop pool ID.
  --execute_time_end
    optional    string    query    End time of the query by execution time. If this parameter is specified, all task records before this time are returned. A time example is 2021-10-01T12:00:00Z.
  --execute_time_start
    optional    string    query    Start time of the query by execution time. If this parameter is specified, all task records after this time are returned. A time example is 2021-10-01T12:00:00Z.
  --limit
    optional    integer    query    Maximum number of desktops that can be returned in a pagination query. The value ranges from 0 to 100. The default value is **10**.
  --offset
    optional    integer    query    Where the pagination query starts. The value starts from **0**.
  --script_id
    optional    string    query    Script ID.
  --script_name
    optional    string    query    Script name.
  --status
    optional    string    query    Execution status. The value can be **SUCCESS** (execution succeeded), **FAILED** (execution failed), **RUNNING** (being executed), or **WAITING** (waiting for execution).
  --task_id
    optional    array<string>    query    Task ID.
  --task_type
    optional    string    query    Type of the task to be queried. SCRIPT and COMMAND are supported.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ShowDesktopPoolsScriptExecTasks --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ShowDesktopPoolsScriptExecTasks --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "desktop_pool_id": "value",
    "execute_time_end": "value",
    "execute_time_start": "value",
    "limit": 1,
    "offset": 1,
    "script_id": "value",
    "script_name": "value",
    "status": "value",
    "task_id": [
      "value1"
    ],
    "task_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace ShowDesktopPoolsScriptExecTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  script_execution_tasks.[N].id
    string    Task ID.
  script_execution_tasks.[N].desktop_pool_id
    string    Desktop pool ID.
  script_execution_tasks.[N].desktop_pool_name
    string    Desktop pool name.
  script_execution_tasks.[N].scripts.[N].id
    string    Script ID.
  script_execution_tasks.[N].scripts.[N].name
    string    Script name.
  script_execution_tasks.[N].command_content
    string    Indicates the command to be executed.
  script_execution_tasks.[N].command_type
    string    Indicates the command line type.
    - POWERSHELL: used by the Windows operating system.
    - BAT: used by the Windows operating system.
    - SHELL: used by the Linux system.
  script_execution_tasks.[N].start_time
    string    Task start time in the "yyyy-MM-ddTHH:mm:ssZ" format.
  script_execution_tasks.[N].end_time
    string    Task end time in the "yyyy-MM-ddTHH:mm:ssZ" format.
  script_execution_tasks.[N].status
    string    Task status. The value can be:
    - **FINISH**: The task has been completed.
    - **FAILED**: The task failed.
    - **RUNNING**: The task is being executed.
    - **INIT**: The task is being initialized.
  script_execution_tasks.[N].success_num
    integer    Number of successes.
  script_execution_tasks.[N].failed_num
    integer    Number of failures.
  script_execution_tasks.[N].skip_num
    integer    Number of skips.
  total_count
    integer    Total number.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "script_execution_tasks": [
    {
      "command_content": "string",
      "command_type": "string",
      "desktop_pool_id": "string",
      "desktop_pool_name": "string",
      "end_time": "string",
      "failed_num": 0,
      "id": "string",
      "scripts": [
        {
          "id": "string",
          "name": "string"
        }
      ],
      "skip_num": 0,
      "start_time": "string",
      "status": "string",
      "success_num": 0
    }
  ],
  "total_count": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

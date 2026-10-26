# ListScriptTasks

Queries script tasks.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/script-execution-tasks`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --execute_time_end
    optional    string    query    End time of the query by execution time. If this parameter is specified, all task records before this time are returned. A time example is 2021-10-01T12:00:00Z.
  --execute_time_start
    optional    string    query    Start time of the query by execution time. If this parameter is specified, all task records after this time are returned. A time example is 2021-10-01T12:00:00Z.
  --limit
    optional    integer    query    The number of records for each query ranges from 1 to 100. The default value is **10**.
  --offset
    optional    integer    query    Query offset. The default value is **0**.
  --resource_group_id
    optional    array<string>    query    Resource group ID of script execution.
  --resource_group_type
    optional    string    query    Resource group type.
  --script_id
    optional    string    query    Script ID.
  --script_name
    optional    string    query    Script name.
  --status
    optional    string    query    Execution status.
  --task_id
    optional    array<string>    query    Script execution task ID.
  --task_type
    optional    string    query    Task type (**SCRIPT** or **COMMAND**).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ListScriptTasks --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ListScriptTasks --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "execute_time_end": "value",
    "execute_time_start": "value",
    "limit": 1,
    "offset": 1,
    "resource_group_id": [
      "value1"
    ],
    "resource_group_type": "value",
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
hcloud Workspace ListScriptTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total number.
  script_tasks.[N].id
    string    Script task ID.
  script_tasks.[N].task_scripts.[N].id
    string    Script ID.
  script_tasks.[N].task_scripts.[N].name
    string    Script name.
  script_tasks.[N].resource_type
    string    Resource type, for example, **DESKTOP**.
  script_tasks.[N].resource_ids.[N]
    array<string>    Resource ID.
  script_tasks.[N].gray_resource_ids.[N]
    array<string>    Resource ID.
  script_tasks.[N].success_num
    integer    Number of successful execution records in a task.
  script_tasks.[N].failed_num
    integer    Number of failed execution records in a task.
  script_tasks.[N].skip_num
    integer    Number of skipped execution records in a task.
  script_tasks.[N].start_time
    string    Start time of script execution.
  script_tasks.[N].end_time
    string    End time of script execution.
  script_tasks.[N].status
    string    Task result.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 0,
  "script_tasks": [
    {
      "end_time": "2024-12-25T07:11:02.540Z",
      "failed_num": 0,
      "gray_resource_ids": [
        "string"
      ],
      "id": "sawafaw12414214awfa",
      "resource_ids": [
        "string"
      ],
      "resource_type": "string",
      "skip_num": 0,
      "start_time": "2024-12-25T07:11:02.540Z",
      "status": "string",
      "success_num": 0,
      "task_scripts": [
        {
          "id": "string",
          "name": "string"
        }
      ]
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

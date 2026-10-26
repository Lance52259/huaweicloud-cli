# ListScriptRecords

Queries script execution records.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/script-execution-records`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --execute_time_end
    optional    string    query    End time of the query by execution time. If this parameter is specified, all execution records before this time are returned. A time example is 2021-10-01T12:00:00Z.
  --execute_time_start
    optional    string    query    Start time of the query by execution time. If this parameter is specified, all execution records after this time are returned. A time example is 2021-10-01T12:00:00Z.
  --is_first_order
    optional    boolean    query    Whether it is the first-batch execution.
  --limit
    optional    integer    query    The number of records for each query ranges from 1 to 100. The default value is **10**.
  --offset
    optional    integer    query    Query offset. The default value is **0**.
  --resource_group_id
    optional    array<string>    query    Resource group ID of script execution.
  --resource_id
    optional    array<string>    query    Resource IDs of script execution.
  --script_id
    optional    array<string>    query    ID of the executed script.
  --script_name
    optional    array<string>    query    Name of the executed script.
  --script_task_id
    optional    string    query    Script execution task ID.
  --show_history
    optional    boolean    query    Whether to query historical records. The default value is **false**. If the value is **true**, both **resource_id** and **script_id** must be transferred.
  --status
    optional    string    query    Script execution status.
  --task_type
    optional    string    query    Task type of the execution record (**SCRIPT** or **COMMAND**).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ListScriptRecords --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ListScriptRecords --skeleton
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
    "is_first_order": true,
    "limit": 1,
    "offset": 1,
    "resource_group_id": [
      "value1"
    ],
    "resource_id": [
      "value1"
    ],
    "script_id": [
      "value1"
    ],
    "script_name": [
      "value1"
    ],
    "script_task_id": "value",
    "show_history": true,
    "status": "value",
    "task_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace ListScriptRecords --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total number.
  script_records.[N].id
    string    Script execution record ID.
  script_records.[N].script_id
    string    Script ID.
  script_records.[N].script_name
    string    Script name.
  script_records.[N].script_task_id
    string    Script execution task ID.
  script_records.[N].resource_id
    string    Resource ID for script execution, for example, desktop ID.
  script_records.[N].resource_name
    string    Resource name for script execution, for example, desktop name.
  script_records.[N].resource_type
    string    Resource type, for example, **DESKTOP**.
  script_records.[N].start_time
    string    Start time of script execution.
  script_records.[N].end_time
    string    End time of script execution.
  script_records.[N].status
    string    Script execution status.
  script_records.[N].execute_order
    integer    Execution batch (**0**: default value; **1**: gray; **2**: non-gray).
  script_records.[N].result_code
    string    Error code.
  script_records.[N].reason
    string    Cause.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 0,
  "script_records": [
    {
      "end_time": "2024-12-25T07:10:49.357Z",
      "execute_order": 0,
      "id": "sawafaw12414214awfa",
      "reason": "string",
      "resource_id": "string",
      "resource_name": "string",
      "resource_type": "string",
      "result_code": "string",
      "script_id": "string",
      "script_name": "string",
      "script_task_id": "string",
      "start_time": "2024-12-25T07:10:49.357Z",
      "status": "string"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

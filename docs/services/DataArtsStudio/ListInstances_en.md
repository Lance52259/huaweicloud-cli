# ListInstances

This API is used to obtain the list of task execution results.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v2/{{project_id}}/quality/instances`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    DataArts Studio Workspace ID
  --end_time
    optional    integer    query    End time of the last query period. The value is a 13-digit timestamp accurate to millisecond.
  --limit
    optional    integer    query    Number of records displayed on each page. The maximum value is **100**.
  --name
    optional    string    query    Rule Name
  --notify_status
    optional    string    query    Notification status. The value can be **NOT_TRIGGERED**, **SUCCESS**, or **FAILED**.
  --offset
    optional    integer    query    Pagination offset
  --run_status
    optional    string    query    Status. The value can be **RUNNING**, **FAILED**, **ALARMING**, **SUCCESS**, **SUSPENDING**, or **UNKNOWN**.
  --start_time
    optional    integer    query    Start time of the last query period. The value is a 13-digit timestamp accurate to millisecond.
  --task_type
    optional    string    query    Task instance type. The value can be **QUALITY_TASK** (quality job) or **CONSISTENCY_TASK** (comparison job).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio ListInstances --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ListInstances --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "end_time": 1,
    "limit": 1,
    "name": "value",
    "notify_status": "value",
    "offset": 1,
    "run_status": "value",
    "start_time": 1,
    "task_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio ListInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Number of instances
  resources.[N].id
    integer    id
  resources.[N].name
    string    Instance name
  resources.[N].task_id
    integer    task id
  resources.[N].task_type
    string    Task type. The value can be **QUALITY_TASK** (quality job) or **CONSISTENCY_TASK** (comparison job).
  resources.[N].run_status
    string    Running status. The value can be **RUNNING**, **FAILED**, **ALARMING**, or **SUCCESS**.
  resources.[N].notify_status
    string    Notification status. The value can be **NOT_TRIGGERED**, **SUCCESS**, or **FAILED**.
  resources.[N].start_time
    integer    Start time
  resources.[N].end_time
    integer    End time
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 2,
  "resources": [
    {
      "end_time": 1661413381000,
      "id": 1012386207306600400,
      "name": "test-1",
      "notify_status": "NOT_TRIGGERED",
      "run_status": "SUCCESS",
      "start_time": 1661413281000,
      "task_id": 1012385458115825700,
      "task_type": "QUALITY_TASK"
    },
    {
      "end_time": 1661413380000,
      "id": 1012386190504218600,
      "name": "test-0",
      "notify_status": "NOT_TRIGGERED",
      "run_status": "SUCCESS",
      "start_time": 1661413277000,
      "task_id": 1012386182149165000,
      "task_type": "CONSISTENCY_TASK"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

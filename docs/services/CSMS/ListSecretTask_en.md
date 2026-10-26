# ListSecretTask

Query the task list.

- Service: CSMS (CSMS)
- API Version: v1
- Request: `GET /v1/{{project_id}}/csms/tasks`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    Number of records returned on each page. Default value: 50.
  --marker
    optional    string    query    Start task ID of pagination query. If this parameter is left blank, the first page is queried.
  --secret_name
    optional    string    query    The name of the secret.
  --status
    optional    string    query    Task status. The options are as follows:
    -SUCCESS: The task is rotated successfully.
    -Failed: Task rotation fails.
  --task_id
    optional    string    query    Task ID.
    This parameter cannot coexist with other parameters.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CSMS ListSecretTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CSMS ListSecretTask --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value",
    "secret_name": "value",
    "status": "value",
    "task_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CSMS ListSecretTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Number of Tasks
  tasks.[N].task_id
    string    Task ID
  tasks.[N].secret_name
    string    Secret name.。
  tasks.[N].rotation_func_urn
    string    The URN of a FunctionGraph function.
  tasks.[N].task_status
    string    Task status.
  tasks.[N].attempt_nums
    integer    Number of task attempts.
  tasks.[N].operate_type
    string    Rotation type.
  tasks.[N].task_time
    integer    Time when a task is created.
  tasks.[N].task_error_code
    string    Task error code.
  tasks.[N].task_error_msg
    string    Task error information.
  next_marker
    string    Next page query address (Task ID at the end of this page).
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "next_marker": "xxxxxx",
  "tasks": [
    {
      "attempt_nums": 3,
      "operate_type": "MULTI_USER",
      "rotation_func_urn": "urn:fss:cn-north-4:xxxxxxxx:function:default:xxxx:xxxxx",
      "secret_name": "xxxx",
      "task_id": "xxxx",
      "task_status": "SUCCESS",
      "task_time": 1715436899000
    }
  ],
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

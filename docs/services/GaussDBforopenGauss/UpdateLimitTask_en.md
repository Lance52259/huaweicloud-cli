# UpdateLimitTask

This API is used to modify a SQL throttling task based on the specific scope and type.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/limit-task/{{task_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Definition**:
    Instance ID, this parameter is the unique identifier for the instance created by the user.
    **Constraints**:
    N/A
    **Range**:
    Can only consist of English letters and numbers, with a length of 36 characters.
    **Default Value**:
    N/A
  --task_id
    required    string    path    **Definition**:
    Throttling task ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --cpu_utilization
    optional    integer    body    **Definition**:
    CPU usage threshold. This parameter is returned with only its integer part retained when the task type is SESSION_ACTIVE_MAX_COUNT.
    **Constraints**:
    N/A
    **Range**:
    [0,100)
    **Default Value**:
    N/A
  --databases
    optional    string    body    **Definition**:
    Databases of the instance. Databases are separated by commas (,).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --end_time
    optional    string    body    **Definition**:
    End time of the throttling task. The format is yyyy-mm-ddThh:mm:ssZ. This parameter is returned when task_scope is set to SQL.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --key_words
    optional    string    body    **Definition**:
    Keyword. This parameter is returned only when the task type is SQL_TYPE.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --memory_utilization
    optional    integer    body    **Definition**:
    Memory usage threshold. This parameter is returned with only its integer part retained when the task type is SESSION_ACTIVE_MAX_COUNT.
    **Constraints**:
    N/A
    **Range**:
    [0,100)
    **Default Value**:
    N/A
  --parallel_size
    optional    integer    body    **Definition**:
    Maximum concurrency.
    **Constraints**:
    N/A
    **Range**:
    [0,2147483647]
    **Default Value**:
    N/A
  --start_time
    optional    string    body    **Definition**:
    Start time of the throttling task. The format is yyyy-mm-ddThh:mm:ssZ. This parameter is returned when task_scope is set to SQL.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --task_name
    optional    string    body    **Definition**:
    Throttling task name.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss UpdateLimitTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss UpdateLimitTask --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "cpu_utilization": 0,
    "databases": "string",
    "end_time": "string",
    "key_words": "string",
    "memory_utilization": 0,
    "parallel_size": 0,
    "start_time": "string",
    "task_name": "string"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "task_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforopenGauss UpdateLimitTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  task_id
    string    **Definition**:
    Throttling task ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  databases
    string    **Definition**:
    Databases of the instance. Databases are separated by commas (,).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  task_name
    string    **Definition**:
    Throttling task name.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  key_words
    string    **Definition**:
    Keyword. This parameter is returned only when the task type is SQL_TYPE.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  parallel_size
    integer    **Definition**:
    Maximum concurrency.
    **Constraints**:
    N/A
    **Range**:
    [0,2147483647]
    **Default Value**:
    N/A
  start_time
    string    **Definition**:
    Start time of the throttling task. The format is yyyy-mm-ddThh:mm:ssZ. This parameter is returned when task_scope is set to SQL.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  end_time
    string    **Definition**:
    End time of the throttling task. The format is yyyy-mm-ddThh:mm:ssZ. This parameter is returned when task_scope is set to SQL.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  cpu_utilization
    integer    **Definition**:
    CPU usage threshold. This parameter is returned with only its integer part retained when the task type is SESSION_ACTIVE_MAX_COUNT.
    **Constraints**:
    N/A
    **Range**:
    [0,100)
    **Default Value**:
    N/A
  memory_utilization
    integer    **Definition**:
    Memory usage threshold. This parameter is returned with only its integer part retained when the task type is SESSION_ACTIVE_MAX_COUNT.
    **Constraints**:
    N/A
    **Range**:
    [0,100)
    **Default Value**:
    N/A
  rule_name
    string    **Definition**:
    Rule name.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  job_id
    string    **Definition**:
    Job ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "limit_task": [
    {
      "end_time": "2023-06-07T01:47:20+0800",
      "parallel_size": 100,
      "start_time": "2023-06-06T01:47:20+0800",
      "task_id": "59b6a1a278844ac48119d86512e0000",
      "task_name": "test1"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

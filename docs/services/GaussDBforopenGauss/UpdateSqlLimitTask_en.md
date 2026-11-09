# UpdateSqlLimitTask

This API is used to update a throttling task based on the new conditions.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `PUT /v3.1/{{project_id}}/instances/{{instance_id}}/limit-task/{{task_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**:
    Language.
    **Constraints**:
    N/A
    **Range**:
    - zh-cn 
    - en-us
    
    **Default Value**:
    en-us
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
  --node_id
    required    string    body    **Definition**:
    ID of the node where the throttling task is executed.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --cpu_utilization
    optional    integer    body    **Definition**:
    CPU usage threshold.
    **Constraints**:
    If limit_type is set to SESSION_ACTIVE_MAX_COUNT, at least one of this parameter or memory_utilization must be specified.
    **Range**:
    The value is an integer in the range [0,100).
    **Default Value**:
    N/A
  --databases
    optional    string    body    **Definition**:
    Database group on a CN node.
    **Constraints**:
    N/A
    **Range**:
    Database strings must be separated by commas (,).
    **Default Value**:
    N/A
  --end_time
    optional    string    body    **Definition**:
    Task end time.
    **Constraints**:
    This parameter is mandatory when task_scope is set to SQL.
    **Range**:
    The value must be later than the task start time. The format must be yyyy-mm-ddThh:mm:ssZ. The current time is the UTC time.
    **Default Value**:
    N/A
  --key_words
    optional    string    body    **Definition**:
    Keyword.
    **Constraints**:
    This parameter is optional only when limit_type is set to SQL_TYPE.
    **Range**:
    A maximum of 100 keywords are allowed. Multiple keywords can be separated by commas (,). Each keyword can contain up to 64 characters.
    **Default Value**:
    N/A
  --memory_utilization
    optional    integer    body    **Definition**:
    Memory usage threshold.
    **Constraints**:
    If limit_type is set to SESSION_ACTIVE_MAX_COUNT, at least one of this parameter or cpu_utilization must be specified.
    **Range**:
    The value is an integer in the range [0,100).
    **Default Value**:
    N/A
  --parallel_size
    optional    integer    body    **Definition**:
    Maximum concurrency.
    **Constraints**:
    N/A
    **Range**:
    An integer greater than or equal to 0.
    **Default Value**:
    N/A
  --start_time
    optional    string    body    **Definition**:
    Task start time. If the value is earlier than the current time, the time obtained by subtracting two minutes from the current time is used.
    **Constraints**:
    This parameter is mandatory when task_scope is set to SQL.
    **Range**:
    The time format must be yyyy-mm-ddThh:mm:ssZ. The current time is the UTC time.
    **Default Value**:
    N/A
  --task_name
    optional    string    body    **Definition**:
    Throttling task name.
    **Constraints**:
    N/A
    **Range**:
    Only letters, underscores (_), digits, and dollar signs ($) are allowed.
    **Default Value**:
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss UpdateSqlLimitTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss UpdateSqlLimitTask --skeleton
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
    "node_id": "string",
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
hcloud GaussDBforopenGauss UpdateSqlLimitTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  job_id
    string    **Definition**:
    Job ID.
    **Range**:
    N/A
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "job_id": "d8819ac11297598d06e591b5786aab86"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

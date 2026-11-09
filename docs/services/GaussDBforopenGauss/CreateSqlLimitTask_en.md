# CreateSqlLimitTask

This API is used to create a SQL throttling task based on the specific scope and type.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `POST /v3.1/{{project_id}}/instances/{{instance_id}}/limit-task`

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
  --limit_type
    required    string    body    **Definition**:
    Throttling type.
    **Constraints**:
    N/A
    **Range**:
    - When task_scope is set to SQL, this parameter value can be SQL_ID or SQL_TYPE.
    - When task_scope is set to SESSION, this parameter value can be SESSION_ACTIVE_MAX_COUNT.
    
    **Default Value**:
    N/A
  --parallel_size
    required    integer    body    **Definition**:
    Maximum concurrency.
    **Constraints**:
    N/A
    **Range**:
    The value can be 0 or a positive integer. Value range: 0 to 2147483647
    **Default Value**:
    N/A
  --task_name
    required    string    body    **Definition**:
    Throttling task name.
    **Constraints**:
    N/A
    **Range**:
    The value can contain up to 100 characters. Only letters, underscores (_), digits, and dollar signs ($) are allowed.
    **Default Value**:
    N/A
  --task_scope
    required    string    body    **Definition**:
    Throttling task scope. Currently, SQL and SESSION are supported.
    **Constraints**:
    N/A
    **Range**:
    - SQL
    - SESSION
    
    **Default Value**:
    N/A
  --cpu_utilization
    optional    integer    body    **Definition**:
    CPU usage threshold.
    **Constraints**:
    If limit_type is set to SESSION_ACTIVE_MAX_COUNT, this parameter is mandatory. This parameter and memory_utilization cannot be both set to 0. If you only need one of them for throttling, set the other threshold to 0.
    **Range**:
    The value is an integer in the range [0,100).
    **Default Value**:
    N/A
  --databases
    optional    string    body    **Definition**:
    Database names. Throttling is applied only to the specified databases. Separate multiple names with commas (,).
    **Constraints**:
    This parameter is mandatory when limit_type is set to SQL_TYPE.
    **Range**:
    N/A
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
    This parameter is mandatory only when limit_type is set to SQL_TYPE.
    **Range**:
    You can enter 2 to 100 keywords and separate multiple keywords by commas (,). Each keyword can contain 2 to 64 characters and cannot start and end with a space. The specifical characters ("\{}) and null are not allowed.
    **Default Value**:
    N/A
  --limit_type_value
    optional    string    body    **Definition**:
    Throttling type value.
    **Constraints**:
    N/A
    **Range**:
    - When limit_type is set to SQL_ID, the value of this parameter is the SQL ID of the selected template.
    - When limit_type is set to SQL_TYPE, the value of this parameter can be select, update, insert, delete, or merge.
    - When limit_type is set to SESSION_ACTIVE_MAX_COUNT, the value of this parameter can only be CPU_OR_MEMORY.
    
    **Default Value**:
    N/A
  --memory_utilization
    optional    integer    body    **Definition**:
    Memory usage threshold.
    **Constraints**:
    If limit_type is set to SESSION_ACTIVE_MAX_COUNT, this parameter is mandatory. This parameter and cpu_utilization cannot be both set to 0. If you only need one of them for throttling, set the other threshold to 0.
    **Range**:
    The value is an integer in the range [0,100).
    **Default Value**:
    N/A
  --node_infos.[N].node_id
    optional    string    body    **Definition**:
    Node ID.
    **Constraints**:
    It must be a node ID of the current instance.
    **Range**:
    N/A
    **Default Value**:
    N/A
  --node_infos.[N].sql_ids.[N]
    optional    array<string>    body    **Definition**:
    IDs of SQL statements executed on a node.
    **Constraints**:
    Up to 10 SQL IDs are allowed per node.
    **Range**:
    N/A
    **Default Value**:
    N/A
  --sql_model
    optional    string    body    **Definition**:
    SQL template.
    **Constraints**:
    This parameter is mandatory if limit_type is set to SQLID.
    **Range**:
    N/A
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
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss CreateSqlLimitTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss CreateSqlLimitTask --skeleton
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
    "limit_type": "string",
    "limit_type_value": "string",
    "memory_utilization": 0,
    "node_infos": [
      {
        "node_id": "string",
        "sql_ids": [
          {}
        ]
      }
    ],
    "parallel_size": 0,
    "sql_model": "string",
    "start_time": "string",
    "task_name": "string",
    "task_scope": "string"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforopenGauss CreateSqlLimitTask --cli-profile=profileName --cli-jsonInput=request.json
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

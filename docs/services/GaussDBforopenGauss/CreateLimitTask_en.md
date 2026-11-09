# CreateLimitTask

This API is used to create a SQL throttling task based on the specific scope and type.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/limit-task`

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
  --limit_type
    required    string    body    **Definition**:
    Throttling task type.
    **Constraints**:
    N/A
    **Range**:
    SQL_ID: SQL ID of the template  SQL_TYPE: SQL type  SESSION_ACTIVE_MAX_COUNT: usage threshold
    **Default Value**:
    N/A
  --limit_type_value
    required    string    body    **Definition**:
    Throttling task type value.
    **Constraints**:
    N/A
    **Range**:
    When limit_type is set to SQL_ID, the value of this parameter is the SQL ID of the selected template.  If limit_type is set to SQL_TYPE, this parameter value can be one of the following SQL operation types: SELECT, UPDATE, INSERT, DELETE, or MERGE.  If limit_type is set to SESSION_ACTIVE_MAX_COUNT type, this parameter value can be CPU_OR_MEMORY.
    **Default Value**:
    N/A
  --parallel_size
    required    integer    body    **Definition**:
    Maximum concurrency.
    **Constraints**:
    N/A
    **Range**:
    [0, 2147483647]
    **Default Value**:
    N/A
  --task_name
    required    string    body    **Definition**:
    Throttling task name.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --task_scope
    required    string    body    **Definition**:
    Throttling task scope.
    **Constraints**:
    N/A
    **Range**:
    Currently, SQL and SESSION are supported.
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
  --node_infos.[N].node_id
    optional    string    body    **Definition**:
    Node ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --node_infos.[N].sql_id
    optional    string    body    **Definition**:
    ID of the SQL statement executed on the node.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --sql_model
    optional    string    body    **Definition**:
    SQL template. This parameter is returned only when the task type is SQL_ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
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
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss CreateLimitTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss CreateLimitTask --skeleton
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
        "sql_id": "string"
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
hcloud GaussDBforopenGauss CreateLimitTask --cli-profile=profileName --cli-jsonInput=request.json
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
  task_scope
    string    **Definition**:
    Throttling task scope.
    **Constraints**:
    N/A
    **Range**:
    Currently, SQL and SESSION are supported.
    **Default Value**:
    N/A
  limit_type
    string    **Definition**:
    Throttling task type.
    **Constraints**:
    N/A
    **Range**:
    SQL_ID: SQL ID of the template  SQL_TYPE: SQL type  SESSION_ACTIVE_MAX_COUNT: usage threshold
    **Default Value**:
    N/A
  limit_type_value
    string    **Definition**:
    Throttling task type value.
    **Constraints**:
    N/A
    **Range**:
    When limit_type is set to SQL_ID, the value of this parameter is the SQL ID of the selected template.  If limit_type is set to SQL_TYPE, this parameter value can be one of the following SQL operation types: SELECT, UPDATE, INSERT, DELETE, or MERGE.  If limit_type is set to SESSION_ACTIVE_MAX_COUNT type, this parameter value can be CPU_OR_MEMORY.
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
  sql_model
    string    **Definition**:
    SQL template. This parameter is returned only when the task type is SQL_ID.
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
  status
    string    **Definition**:
    Throttling task status.
    **Constraints**:
    N/A
    **Range**:
    CREATING: The task is being created.  UPDATING: The data is being updated.  DELETING: The data is being deleted.  WAIT_EXECUTE: The task is in the waiting state.  EXECUTING: The task is being executed.  TIME_OVER: The operation timed out.  DELETED: The object has been deleted.  CREATE_FAILED: The creation operation failed.  UPDATE_FAILED: The update operation failed.  DELETE_FAILED: The deletion operation failed.  EXCEPTION: An exception or error occurred during the operation.  NODE_SHUT_DOWN: The node has been shut down.
    **Default Value**:
    N/A
  instance_id
    string    **Definition**:
    Instance ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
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
  parallel_size
    integer    **Definition**:
    Maximum concurrency.
    **Constraints**:
    N/A
    **Range**:
    [0, 2147483647]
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
  created
    string    **Definition**:
    Creation time. The format is yyyy-mm-ddThh:mm:ss+0000.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  updated
    string    **Definition**:
    Update time. The format is yyyy-mm-ddThh:mm:ss+0000.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  creator
    string    **Definition**:
    Creator.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  modifier
    string    **Definition**:
    Modifier.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  node_infos.[N].node_id
    string    **Definition**:
    Node ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  node_infos.[N].sql_id
    string    **Definition**:
    ID of the SQL statement executed on the node.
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
  "created": "2023-06-06T01:47:20+0800",
  "creator": "dbs_01",
  "databases": "test1",
  "end_time": "2023-06-07T01:47:20+0800",
  "key_words": "test",
  "limit_type": "SQL_TYPE",
  "limit_type_value": "select",
  "parallel_size": 100,
  "rule_name": "dsa48119d86512e0000bin066a1a27",
  "start_time": "2023-06-06T01:47:20+0800",
  "status": "creating",
  "task_id": "59b6a1a278844ac48119d86512e0000",
  "task_name": "test1",
  "updated": "2023-06-06T01:47:20+0800"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

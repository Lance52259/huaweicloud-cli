# ListLimitTask

This API is used to query SQL throttling tasks based on search criteria.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/limit-task-list`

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
  --end_time
    optional    string    query    **Definition**:
    Throttling task end time.
    **Constraints**:
    The time format must be yyyy-mm-ddThh:mm:ssZ. The current time is the UTC time.
    **Range**:
    N/A
    **Default Value**:
    N/A
  --limit
    optional    integer    query    **Definition**:
    Number of records returned by a query.
    **Constraints**:
    The value cannot be a negative number.
    **Range**:
    [1,100]
    **Default Value**:
    10
  --limit_type
    optional    string    query    **Definition**:
    Throttling type.
    **Constraints**:
    N/A
    **Range**:
    SQL_ID: SQL ID of the template  SQL_TYPE: SQL type  SESSION_ACTIVE_MAX_COUNT: usage threshold
    **Default Value**:
    N/A
  --limit_type_value
    optional    string    query    **Definition**:
    Throttling type value. Fuzzy match is supported.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --offset
    optional    integer    query    **Definition**:
    N/A
    **Constraints**:
    The value must be a non-negative integer.
    **Range**:
    0~10000
    **Default Value**:
    0: The query starts from the first data record.
  --rule_name
    optional    string    query    **Definition**:
    Rule name.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --sql_model
    optional    string    query    **Definition**:
    SQL template. Fuzzy match is supported.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --start_time
    optional    string    query    **Definition**:
    Throttling task start time.
    **Constraints**:
    The time format must be yyyy-mm-ddThh:mm:ssZ. The current time is the UTC time.
    **Range**:
    N/A
    **Default Value**:
    N/A
  --task_name
    optional    string    query    **Definition**:
    Throttling task name. Fuzzy match is supported.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --task_scope
    optional    string    query    **Definition**:
    Throttling task scope.
    **Constraints**:
    N/A
    **Range**:
    Currently, SQL and SESSION are supported.
    **Default Value**:
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss ListLimitTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ListLimitTask --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "end_time": "value",
    "limit": 1,
    "limit_type": "value",
    "limit_type_value": "value",
    "offset": 1,
    "rule_name": "value",
    "sql_model": "value",
    "start_time": "value",
    "task_name": "value",
    "task_scope": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforopenGauss ListLimitTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  limit_task_list.[N].task_id
    string    **Definition**:
    Throttling task ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  limit_task_list.[N].task_scope
    string    **Definition**:
    Throttling task scope.
    **Constraints**:
    N/A
    **Range**:
    Currently, SQL and SESSION are supported.
    **Default Value**:
    N/A
  limit_task_list.[N].limit_type
    string    **Definition**:
    Throttling task type.
    **Constraints**:
    N/A
    **Range**:
    SQL_ID: SQL ID of the template  SQL_TYPE: SQL type  SESSION_ACTIVE_MAX_COUNT: usage threshold
    **Default Value**:
    N/A
  limit_task_list.[N].limit_type_value
    string    **Definition**:
    Throttling task type value.
    **Constraints**:
    N/A
    **Range**:
    When limit_type is set to SQL_ID, the value of this parameter is the SQL ID of the selected template.  If limit_type is set to SQL_TYPE, this parameter value can be one of the following SQL operation types: SELECT, UPDATE, INSERT, DELETE, or MERGE.  If limit_type is set to SESSION_ACTIVE_MAX_COUNT type, this parameter value can be CPU_OR_MEMORY.
    **Default Value**:
    N/A
  limit_task_list.[N].task_name
    string    **Definition**:
    Throttling task name.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  limit_task_list.[N].databases
    string    **Definition**:
    Databases of the instance. Databases are separated by commas (,).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  limit_task_list.[N].sql_model
    string    **Definition**:
    SQL template. This parameter is returned only when the task type is SQL_ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  limit_task_list.[N].key_words
    string    **Definition**:
    Keyword. This parameter is returned only when the task type is SQL_TYPE.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  limit_task_list.[N].status
    string    **Definition**:
    Throttling task status.
    **Constraints**:
    N/A
    **Range**:
    CREATING: The task is being created.  UPDATING: The data is being updated.  DELETING: The data is being deleted.  WAIT_EXECUTE: The task is in the waiting state.  EXECUTING: The task is being executed.  TIME_OVER: The operation timed out.  DELETED: The object has been deleted.  CREATE_FAILED: The creation operation failed.  UPDATE_FAILED: The update operation failed.  DELETE_FAILED: The deletion operation failed.  EXCEPTION: An exception or error occurred during the operation.  NODE_SHUT_DOWN: The node has been shut down.
    **Default Value**:
    N/A
  limit_task_list.[N].instance_id
    string    **Definition**:
    Instance ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  limit_task_list.[N].rule_name
    string    **Definition**:
    Rule name.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  limit_task_list.[N].parallel_size
    integer    **Definition**:
    Maximum concurrency.
    **Constraints**:
    N/A
    **Range**:
    [0, 2147483647]
    **Default Value**:
    N/A
  limit_task_list.[N].start_time
    string    **Definition**:
    Start time of the throttling task. The format is yyyy-mm-ddThh:mm:ssZ. This parameter is returned when task_scope is set to SQL.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  limit_task_list.[N].end_time
    string    **Definition**:
    End time of the throttling task. The format is yyyy-mm-ddThh:mm:ssZ. This parameter is returned when task_scope is set to SQL.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  limit_task_list.[N].cpu_utilization
    integer    **Definition**:
    CPU usage threshold. This parameter is returned with only its integer part retained when the task type is SESSION_ACTIVE_MAX_COUNT.
    **Constraints**:
    N/A
    **Range**:
    [0,100)
    **Default Value**:
    N/A
  limit_task_list.[N].memory_utilization
    integer    **Definition**:
    Memory usage threshold. This parameter is returned with only its integer part retained when the task type is SESSION_ACTIVE_MAX_COUNT.
    **Constraints**:
    N/A
    **Range**:
    [0,100)
    **Default Value**:
    N/A
  limit_task_list.[N].created
    string    **Definition**:
    Creation time. The format is yyyy-mm-ddThh:mm:ss+0000.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  limit_task_list.[N].updated
    string    **Definition**:
    Update time. The format is yyyy-mm-ddThh:mm:ss+0000.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  limit_task_list.[N].creator
    string    **Definition**:
    Creator.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  limit_task_list.[N].modifier
    string    **Definition**:
    Modifier.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  limit_task_list.[N].node_infos.[N].node_id
    string    **Definition**:
    Node ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  limit_task_list.[N].node_infos.[N].sql_id
    string    **Definition**:
    ID of the SQL statement executed on the node.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  limit
    integer    **Definition**:
    Number of records returned by a query.
    **Constraints**:
    N/A
    **Range**:
    0~100
    **Default Value**:
    N/A
  offset
    integer    **Definition**:
    Index offset.
    **Constraints**:
    N/A
    **Range**:
    0~10000
    **Default Value**:
    N/A
  total_count
    integer    **Definition**:
    Total number of throttling tasks.
    **Constraints**:
    N/A
    **Range**:
    0~10000
    **Default Value**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "limit": 10,
  "list": [
    {
      "cpu_utilization": null,
      "databases": "test1",
      "end_time": "2023-06-07T01:47:20+0800",
      "instance_id": "7912cd1077b2413fbd6f39a044777537in14",
      "key_words": null,
      "limit_type": "SQL_ID",
      "limit_type_value": "39b6a1a",
      "memory_utilization": null,
      "node_infos": [
        {
          "node_id": "e603348513654c209e4b955d98324655no14",
          "sql_id": "39b6a1a"
        }
      ],
      "parallel_size": 100,
      "rule_name": "dsa48119d86512e0000bin066a1a27",
      "sql_model": "select * from table where id = {id}",
      "start_time": "2023-06-06T01:47:20+0800",
      "status": "creating",
      "task_id": "59b6a1a278844ac48119d86512e0000",
      "task_name": "test1",
      "task_scope": "SQL"
    }
  ],
  "offset": 1,
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

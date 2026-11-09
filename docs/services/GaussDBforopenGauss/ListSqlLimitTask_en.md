# ListSqlLimitTask

This API is used to query throttling tasks based on specified criteria.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `POST /v3.1/{{project_id}}/instances/{{instance_id}}/limit-task-list`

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
  --limit
    required    integer    body    **Definition**:
    Number of records returned by a query.
    **Constraints**:
    N/A
    **Range**:
    The value must be a positive integer ranging from 1 to 100.
    **Default Value**:
    10
  --offset
    required    integer    body    **Definition**:
    Index offset. The query starts from the next piece of data indexed by this parameter.
    **Constraints**:
    N/A
    **Range**:
    0 - 10000
    **Default Value**:
    0: The query starts from the first data record.
  --limit_type
    optional    string    body    **Definition**:
    Throttling type.
    **Constraints**:
    N/A
    **Range**:
    The value can be SQL_ID, SQL_TYPE, or SESSION_ACTIVE_MAX_COUNT.
    **Default Value**:
    N/A
  --limit_type_value
    optional    string    body    **Definition**:
    Throttling type value. Fuzzy match is supported.
    **Constraints**:
    N/A
    **Range**:
    The value can contain 1 to 19 characters, including only letters, digits, and underscores (_).
    **Default Value**:
    N/A
  --node_ids.[N]
    optional    array<string>    body    **Definition**:
    Node IDs for the throttling tasks.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --rule_name
    optional    string    body    **Definition**:
    Rule name.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --sql_id
    optional    string    body    **Definition**:
    SQL ID of a throttling task.
    **Constraints**:
    N/A
    **Range**:
    The value can be a positive integer consisting of 1 to 19 digits. The first digit cannot be 0.
    **Default Value**:
    N/A
  --task_name
    optional    string    body    **Definition**:
    Throttling task name. Fuzzy match is supported.
    **Constraints**:
    N/A
    **Range**:
    The value can contain 1 to 100 characters, including only letters, digits, hyphens (-), underscores (_), and dollar signs ($).
    **Default Value**:
    N/A
  --task_scope
    optional    string    body    **Definition**:
    Throttling task scope.
    **Constraints**:
    N/A
    **Range**:
    The value can be SQL or SESSION.
    **Default Value**:
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss ListSqlLimitTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ListSqlLimitTask --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "limit": 0,
    "limit_type": "string",
    "limit_type_value": "string",
    "node_ids": [
      {}
    ],
    "offset": 0,
    "rule_name": "string",
    "sql_id": "string",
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
hcloud GaussDBforopenGauss ListSqlLimitTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  limit_task_list.[N].task_id
    string    **Definition**:
    Throttling task ID.
    **Range**:
    N/A
  limit_task_list.[N].task_scope
    string    **Definition**:
    Throttling task scope.
    **Range**:
    N/A
  limit_task_list.[N].limit_type
    string    **Definition**:
    Throttling task type.
    **Range**:
    N/A
  limit_task_list.[N].limit_type_value
    string    **Definition**:
    Throttling task type value.
    **Range**:
    N/A
  limit_task_list.[N].task_name
    string    **Definition**:
    Throttling task name.
    **Range**:
    N/A
  limit_task_list.[N].databases
    string    **Definition**:
    Database group on a CN node.
    **Range**:
    Database strings must be separated by commas (,).
  limit_task_list.[N].key_words
    string    **Definition**:
    Keyword.
    **Range**:
    N/A
  limit_task_list.[N].status
    string    **Definition**:
    Throttling task status.
    **Range**:
    The value can be CREATING, UPDATING, DELETING, WAIT_EXECUTE, EXECUTING, TIME_OVER, DELETED, CREATE_FAILED, UPDATE_FAILED, DELETE_FAILED, EXCEPTION, or NODE_SHUT_DOWN.
  limit_task_list.[N].instance_id
    string    **Definition**:
    Instance ID.
    **Range**:
    N/A
  limit_task_list.[N].rule_name
    string    **Definition**:
    Rule name.
    **Range**:
    N/A
  limit_task_list.[N].parallel_size
    integer    **Definition**:
    Maximum concurrency.
    **Range**:
    N/A
  limit_task_list.[N].start_time
    string    **Definition**:
    Throttling task start time.
    **Range**:
    The time format must be yyyy-mm-ddThh:mm:ssZ. The current time is the UTC time.
  limit_task_list.[N].end_time
    string    **Definition**:
    Throttling task end time.
    **Range**:
    The time format must be yyyy-mm-ddThh:mm:ssZ. The current time is the UTC time.
  limit_task_list.[N].cpu_utilization
    integer    **Definition**:
    CPU usage. A value is assigned only when limit_type is set to SESSION_ACTIVE_MAX_COUNT.
    **Range**:
    N/A
  limit_task_list.[N].memory_utilization
    integer    **Definition**:
    Memory usage. A value is assigned only when limit_type is set to SESSION_ACTIVE_MAX_COUNT.
    **Range**:
    N/A
  limit
    integer    **Definition**:
    Number of records returned by a query.
    **Range**:
    N/A
  offset
    integer    **Definition**:
    Index offset.
    **Range**:
    N/A
  total_count
    integer    **Definition**:
    Total number.
    **Range**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "limit": 10,
  "limit_task_list": [
    {
      "cpu_utilization": null,
      "databases": "test1",
      "end_time": "2023-12-30T02:00:00Z",
      "instance_id": "39b6a1a278844ac48119d86512e0000bin06",
      "key_words": null,
      "limit_type": "SQL_ID",
      "memory_utilization": null,
      "parallel_size": 100,
      "rule_name": "dsa48119d86512e0000bin066a1a27",
      "start_time": "2023-12-30T02:00:00Z",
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

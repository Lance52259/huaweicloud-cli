# ListFullSqlTasks

After SQL Explorer is enabled, you can query the SQL insight task list. Only paid instances are supported.

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/full-sql-tasks`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type
  --instance_id
    required    string    path    Instance ID
  --asc
    optional    boolean    query    Sorting order (true:ascending order; false:descending order)
  --create_at_left
    optional    integer    query    Minimum task creation time in Unix timestamp format, in milliseconds.
  --create_at_right
    optional    integer    query    Maximum task creation time in Unix timestamp format, in milliseconds.
  --db_name
    optional    string    query    Database name
  --keyword
    optional    string    query    Keyword
  --limit
    optional    integer    query    Number of records on each page. The maximum value is **100**.
  --operation
    optional    string    query    Operation type
  --page
    optional    integer    query    Page number
  --range_left
    optional    integer    query    Minimum task start and end time in Unix timestamp format, in milliseconds.
  --range_right
    optional    integer    query    Maximum task start and end time in Unix timestamp format, in milliseconds.
  --sort_field
    optional    string    query    Sorting field (create_at: task creation time, range_start_at,range_end_at: task start time and end time).
  --sql_template_id
    optional    string    query    SQL template ID
  --status
    optional    string    query    Execution status (0:success; 1:failure)
  --thread_id
    optional    string    query    Thread ID
  --trx_id
    optional    string    query    Transaction ID
  --user
    optional    string    query    User name
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS ListFullSqlTasks --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ListFullSqlTasks --skeleton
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
    "asc": true,
    "create_at_left": 1,
    "create_at_right": 1,
    "db_name": "value",
    "keyword": "value",
    "limit": 1,
    "operation": "value",
    "page": 1,
    "range_left": 1,
    "range_right": 1,
    "sort_field": "value",
    "sql_template_id": "value",
    "status": "value",
    "thread_id": "value",
    "trx_id": "value",
    "user": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS ListFullSqlTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  tasks.[N].id
    integer    Task ID
  tasks.[N].instance_id
    string    Instance ID
  tasks.[N].instance_name
    string    Instance name
  tasks.[N].node_id
    string    Node ID
  tasks.[N].start_at
    integer    Start time in Unix timestamp format, in milliseconds
  tasks.[N].end_at
    integer    End time in Unix timestamp format, in milliseconds
  tasks.[N].batch_id
    string    Batch ID
  tasks.[N].user_list.[N]
    array<string>    User
  tasks.[N].keyword.[N]
    array<string>    Keyword
  tasks.[N].db_list.[N]
    array<string>    Database name
  tasks.[N].operation_list.[N]
    array<string>    Operation type
  tasks.[N].thread_id_list.[N]
    array<string>    Thread ID
  tasks.[N].trx_id_list.[N]
    array<string>    Thread ID
  tasks.[N].status_list.[N]
    array<string>    Execution status. The value can be **0** (success) or **1** (failure).
  tasks.[N].sql_template_ids.[N]
    array<string>    SQL template ID
  tasks.[N].status
    integer    Task status. The value can be **0** (waiting for parsing), **1** (parsing in progress), **2** (parsing completed) or **-1** (failed).
  tasks.[N].progress
    number    Task progress. The value ranges from 0 to 100.
  tasks.[N].reason
    string    Failure reason.
  tasks.[N].create_at
    integer    Create time in Unix timestamp format, in milliseconds
  tasks.[N].update_at
    integer    Update time in Unix timestamp format, in milliseconds
  total
    integer    Total number
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "tasks": [
    {
      "create_at": 1738740285113,
      "end_at": 1738720800000,
      "id": 1128,
      "instance_id": "da304cd5bbb944de828759bc7be3d3fein01",
      "progress": 100,
      "start_at": 1738717200000,
      "status": 2,
      "update_at": 1738740294826
    }
  ],
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

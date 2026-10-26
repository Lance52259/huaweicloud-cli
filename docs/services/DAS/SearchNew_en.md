# SearchNew

Search full sql

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/fullsql/search`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --end_at
    required    integer    query    End time (Unix timestamp), in milliseconds
  --instance_id
    required    string    query    Instance ID, unique identifier of the instance
  --start_at
    required    integer    query    Start time (Unix timestamp), in milliseconds
  --affect_max
    optional    integer    query    Maximum affected rows
  --affect_min
    optional    integer    query    Min affect row count
  --asc
    optional    boolean    query    Sort order, true (ascending), false (descending)
  --client_ip_list
    optional    string    query    Client IP
  --cost_max
    optional    number    query    Max execution time（ms）
  --cost_min
    optional    number    query    Min execution time（ms）
  --db_list
    optional    string    query    Database, can be combined, separated by commas
  --fuzzy
    optional    string    query    is fuzzy
  --keyword
    optional    string    query    Keywords
  --node_id
    optional    string    query    Node ID, unique identifier of the instance node
  --operation_list
    optional    string    query    Operation type, can be combined, separated by commas
  --page_no
    optional    integer    query    Page number
  --page_size
    optional    integer    query    Number of records per page
  --return_max
    optional    integer    query    Maximum return rows
  --return_min
    optional    integer    query    Min return rows
  --scan_max
    optional    integer    query    Maximum scan rows
  --scan_min
    optional    integer    query    Min scan rows
  --session_id_list
    optional    string    query    Session ID
  --sort_field
    optional    string    query    Sort field
  --sql_template_ids
    optional    string    query    SQLTemplate ID
  --status_list
    optional    string    query    Execution status, can be combined, separated by commas
  --task_id
    optional    integer    query    Full SQL Task ID
  --task_ids
    optional    array<integer>    query    Full SQL Task IDs
  --thread_id_list
    optional    string    query    Thread ID
  --trx_id_list
    optional    string    query    Transaction ID
  --user_list
    optional    string    query    Username
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS SearchNew --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS SearchNew --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "affect_max": 1,
    "affect_min": 1,
    "asc": true,
    "client_ip_list": "value",
    "cost_max": 1,
    "cost_min": 1,
    "db_list": "value",
    "end_at": 1,
    "fuzzy": "value",
    "instance_id": "value",
    "keyword": "value",
    "node_id": "value",
    "operation_list": "value",
    "page_no": 1,
    "page_size": 1,
    "return_max": 1,
    "return_min": 1,
    "scan_max": 1,
    "scan_min": 1,
    "session_id_list": "value",
    "sort_field": "value",
    "sql_template_ids": "value",
    "start_at": 1,
    "status_list": "value",
    "task_id": 1,
    "task_ids": [
      "value1"
    ],
    "thread_id_list": "value",
    "trx_id_list": "value",
    "user_list": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS SearchNew --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  sql_item_dto_list.[N].id
    string    SQL ID
  sql_item_dto_list.[N].operate_type
    string    Operation type
  sql_item_dto_list.[N].sql_template_id
    string    Template ID
  sql_item_dto_list.[N].instance_id
    string    Instance ID
  sql_item_dto_list.[N].sql
    string    SQL script
  sql_item_dto_list.[N].database
    string    Database name
  sql_item_dto_list.[N].thread_id
    integer    Thread ID
  sql_item_dto_list.[N].username
    string    User name
  sql_item_dto_list.[N].client_ip
    string    Client IP
  sql_item_dto_list.[N].status
    integer    Execution status
  sql_item_dto_list.[N].execute_cost
    number    Execution time (ms)
  sql_item_dto_list.[N].execute_at
    number    Execution time point (ms)
  sql_item_dto_list.[N].rows_affected
    integer    Update rows
  sql_item_dto_list.[N].rows_examined
    integer    Scan rows
  sql_item_dto_list.[N].lock_wait_time
    number    Lock wait time
  sql_item_dto_list.[N].rows_returned
    integer    Return rows
  sql_item_dto_list.[N].trx_id
    integer    Transaction ID
  sql_item_dto_list.[N].cpu_time
    integer    CPU time
  sql_item_dto_list.[N].send_bytes
    integer    Network bytes sent
  sql_item_dto_list.[N].query_tables
    string    Query all table names in (format database.table|database.table)
  sql_item_dto_list.[N].innodb_io_read_bytes
    integer    Physical IO read bytes
  sql_item_dto_list.[N].innodb_io_read
    integer    Physical IO read count
  sql_item_dto_list.[N].innodb_io_read_wait
    number    Physical IO read wait time (ms)
  sql_item_dto_list.[N].innodb_lock_wait
    number    Row lock wait time (ms)
  sql_item_dto_list.[N].innodb_queue_wait
    number    Wait time entering innodb (ms)
  sql_item_dto_list.[N].kernel_version
    string    Kernel version number
  sql_item_dto_list.[N].query_time_detail
    string    The detailed time consumption of each stage of SQL execution
  sql_item_dto_list.[N].session_id
    string    Session ID
  sql_item_dto_list.[N].error_no
    integer    Error code
  sql_item_dto_list.[N].node_id
    string    Node ID, unique identifier of the instance node
  sql_item_dto_list.[N].logical_reads
    integer    sqlserver IO logical reads
  sql_item_dto_list.[N].physical_reads
    integer    sqlserver IO physical reads
  sql_item_dto_list.[N].writes
    integer    sqlserver IO writes
  sql_item_dto_list.[N].app_name
    string    sqlserver app name
  total
    integer    Total count
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

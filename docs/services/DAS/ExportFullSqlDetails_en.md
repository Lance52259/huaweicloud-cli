# ExportFullSqlDetails

After SQL Explorer is enabled, you can create an SQL insight task and export full SQL details by node, user name, database, or operation type. This function supports only paid instances.

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/full-sql-search`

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
  --end_at
    required    integer    query    End time in Unix timestamp format, in milliseconds
  --start_at
    required    integer    query    Start time in Unix timestamp format, in milliseconds
  --affect_max
    optional    integer    query    Maximum number of affected rows
  --affect_min
    optional    integer    query    Minimum number of affected rows
  --asc
    optional    boolean    query    Sorting order (true:ascending order; false:descending order)
  --client_ip_list
    optional    string    query    Client IPs, which can be combined and separated by spaces.
  --cost_max
    optional    number    query    Maximum execution duration (ms)
  --cost_min
    optional    number    query    Minimum execution duration (ms)
  --db_list
    optional    string    query    Database name, which can be combined and separated by spaces.
  --fuzzy
    optional    string    query    Whether fuzzy match is enabled
  --keyword
    optional    string    query    Keywords, which can be combined and separated by commas.
  --limit
    optional    integer    query    Number of records on each page. The maximum value is **100**.
  --node_id
    optional    string    query    Node ID
  --operation_list
    optional    string    query    Operation type, which can be combined and separated by spaces.
  --page
    optional    integer    query    Page number
  --return_max
    optional    integer    query    Maximum number of returned rows.
  --return_min
    optional    integer    query    Minimum number of returned rows.
  --scan_max
    optional    integer    query    Maximum number of lines to be scanned
  --scan_min
    optional    integer    query    Minimum number of lines to be scanned
  --session_id_list
    optional    string    query    Session IDs, which can be combined and separated by spaces.
  --sort_field
    optional    string    query    Sorting field (execute_at: execution time, execute_cost: execution time, lock_wait_time: lock waiting time, rows_examined: number of scanned rows, and rows_returned: number of returned rows).
  --sql_template_ids
    optional    string    query    SQL template IDs, which can be combined and separated by spaces.
  --status_list
    optional    string    query    Execution status (0:success; 1:failure, which can be combined and separated by spaces).
  --task_ids
    optional    array<integer>    query    SQL insight task ID list. SQL insight tasks whose time range is longer than one day are split into multiple tasks for parsing in the background. In this scenario, multiple tasks can be filtered and exported.
  --thread_id_list
    optional    string    query    Thread IDs, which can be combined and separated by spaces.
  --trx_id_list
    optional    string    query    Transaction IDs, which can be combined and separated by spaces.
  --user_list
    optional    string    query    User name, which can be combined and separated by spaces.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS ExportFullSqlDetails --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ExportFullSqlDetails --skeleton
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
    "affect_max": 1,
    "affect_min": 1,
    "asc": true,
    "client_ip_list": "value",
    "cost_max": 1,
    "cost_min": 1,
    "db_list": "value",
    "end_at": 1,
    "fuzzy": "value",
    "keyword": "value",
    "limit": 1,
    "node_id": "value",
    "operation_list": "value",
    "page": 1,
    "return_max": 1,
    "return_min": 1,
    "scan_max": 1,
    "scan_min": 1,
    "session_id_list": "value",
    "sort_field": "value",
    "sql_template_ids": "value",
    "start_at": 1,
    "status_list": "value",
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
hcloud DAS ExportFullSqlDetails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  full_sql_details.[N].sql
    string    SQL statement
  full_sql_details.[N].sql_template_id
    string    SQL template ID
  full_sql_details.[N].operate_type
    string    Operation type
  full_sql_details.[N].status
    string    Status
  full_sql_details.[N].error_no
    string    Error code
  full_sql_details.[N].database
    string    Database name
  full_sql_details.[N].thread_id
    string    Thread ID
  full_sql_details.[N].client
    string    Client
  full_sql_details.[N].user
    string    User
  full_sql_details.[N].execute_at
    integer    Execution start time, which is in the format of unix_timestamp. The unit is millisecond.
  full_sql_details.[N].query_time
    number    Execution duration, in milliseconds
  full_sql_details.[N].lock_time
    number    Lock wait time, in milliseconds
  full_sql_details.[N].rows_examined
    integer    Rows scanned
  full_sql_details.[N].rows_sent
    integer    Rows returned
  full_sql_details.[N].rows_affected
    integer    Rows updated
  full_sql_details.[N].trx_id
    integer    Transaction ID
  full_sql_details.[N].cpu_time
    number    CPU duration, in milliseconds
  full_sql_details.[N].send_bytes
    integer    Number of bytes sent by the network
  full_sql_details.[N].query_tables
    string    Names of all tables in the query
  full_sql_details.[N].innodb_io_read_bytes
    integer    Number of physical I/O read bytes
  full_sql_details.[N].innodb_io_read
    integer    Number of physical I/O reads
  full_sql_details.[N].innodb_io_read_wait
    number    Physical I/O read waiting time, in milliseconds
  full_sql_details.[N].innodb_lock_wait
    number    Row lock waiting duration, in milliseconds
  full_sql_details.[N].innodb_queue_wait
    number    Waiting time for entering the innodb database, in milliseconds
  full_sql_details.[N].kernel_version
    string    Kernel version, which is used by DDM instances
  full_sql_details.[N].query_time_detail
    string    The time consumed by each SQL execution phase, which is used by DDM instances
  full_sql_details.[N].session_id
    string    Session ID
  full_sql_details.[N].node_id
    string    Node ID
  total
    integer    Total number
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "full_sql_details": [
    {
      "client": "100.79.3.154",
      "cpu_time": 0,
      "database": "test_db",
      "error_no": "",
      "execute_at": 1738808280958,
      "lock_time": 0,
      "node_id": "fec05693c76c4f389561051db430324cno01",
      "operate_type": "select",
      "query_time": 90000,
      "rows_affected": 0,
      "rows_examined": 0,
      "rows_sent": 1,
      "sql": "select sleep(90)",
      "sql_template_id": "AAD913807ECE9C66",
      "status": "success",
      "thread_id": "5866666",
      "trx_id": 0,
      "user": "root"
    }
  ],
  "total": 1036
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

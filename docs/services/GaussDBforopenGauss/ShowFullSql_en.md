# ShowFullSql

This API is used to query details of a single SQL statement. For a distributed instance, you can query the complete execution records of a SQL statement, including the SQL statement execution history on both CNs and DNs.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/full-sqls/{{sql_exec_id}}`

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
  --sql_exec_id
    required    string    path    **Definition**:
    Unique SQL ID, which corresponds to the kernel parameter debug_query_id.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --id
    optional    integer    query    **Definition**:
    Unique key ID of the collected full SQL statement records.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --sql_id
    optional    string    query    **Definition**:
    Normalized SQL ID, which corresponds to the kernel parameter unique_sql_id.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss ShowFullSql --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ShowFullSql --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "sql_exec_id": "value"
  },
  "query": {
    "id": 1,
    "sql_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforopenGauss ShowFullSql --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  trace_statistics.hit_rate
    number    **Definition**:
    Hit rate.
    **Range**:
    N/A
  trace_statistics.db_time
    integer    **Definition**:
    Valid DB time.
    **Range**:
    N/A
  trace_statistics.cpu_time
    integer    **Definition**:
    CPU time (unit: μs).
    **Range**:
    N/A
  trace_statistics.io_time
    integer    **Definition**:
    I/O time (unit: μs).
    **Range**:
    N/A
  trace_statistics.execution_time
    integer    **Definition**:
    Execution time in the executor (unit: μs).
    **Range**:
    N/A
  trace_statistics.scan_rows
    integer    **Definition**:
    Scanned rows.
    **Range**:
    N/A
  trace_statistics.update_rows
    integer    **Definition**:
    Updated rows.
    **Range**:
    N/A
  trace_statistics.insert_rows
    integer    **Definition**:
    Inserted rows.
    **Range**:
    N/A
  trace_statistics.delete_rows
    integer    **Definition**:
    Deleted rows.
    **Range**:
    N/A
  components.[N].component_id
    string    **Definition**:
    Component ID.
    **Range**:
    N/A
  components.[N].db_name
    string    **Definition**:
    Database name.
    **Range**:
    N/A
  components.[N].schema_name
    string    **Definition**:
    Schema name.
    **Range**:
    N/A
  components.[N].origin_node
    string    **Definition**:
    Original node.
    **Range**:
    N/A
  components.[N].username
    string    **Definition**:
    Username.
    **Range**:
    N/A
  components.[N].application_name
    string    **Definition**:
    Name of the application that sends a request.
    **Range**:
    N/A
  components.[N].client_addr
    string    **Definition**:
    IP address of the client that initiated the request.
    **Range**:
    N/A
  components.[N].client_port
    string    **Definition**:
    Port number of the client that initiated the request.
    **Range**:
    N/A
  components.[N].parent_sql_id
    string    **Definition**:
    Normalized SQL ID of the outer SQL statement.
    **Range**:
    N/A
  components.[N].sql_id
    string    **Definition**:
    Normalized SQL ID, which corresponds to the kernel parameter unique_sql_id.
    **Range**:
    N/A
  components.[N].sql_exec_id
    string    **Definition**:
    Unique SQL ID, which corresponds to the kernel parameter debug_query_id.
    **Range**:
    N/A
  components.[N].transaction_id
    string    **Definition**:
    Transaction ID, which corresponds to the kernel parameter debug_query_id.
    **Range**:
    N/A
  components.[N].trace_id
    string    **Definition**:
    Link ID.
    **Range**:
    N/A
  components.[N].query
    string    **Definition**:
    Normalized SQL statement.
    **Range**:
    N/A
  components.[N].sql
    string    **Definition**:
    Original SQL text after parsing.
    When track_stmt_parameter is enabled, variables in the collected SQL text are replaced with their actual values, so you can see the original SQL statement. However, for SQL text collected when track_stmt_parameter is disabled, the original values of the variables cannot be retrieved, and no content will be displayed here.
    **Range**:
    N/A
  components.[N].thread_id
    string    **Definition**:
    Thread ID.
    **Range**:
    N/A
  components.[N].session_id
    string    **Definition**:
    Session ID.
    **Range**:
    N/A
  components.[N].start_time
    string    **Definition**:
    Start time in the yyyy-mm-ddThh:mm:ss.SSSSSZ format.
    **Range**:
    N/A
  components.[N].finish_time
    string    **Definition**:
    End time in the yyyy-mm-ddThh:mm:ss.SSSSSZ format.
    **Range**:
    N/A
  components.[N].slow_query_threshold
    integer    **Definition**:
    Slow SQL threshold.
    **Range**:
    N/A
  components.[N].n_soft_parse
    integer    **Definition**:
    Number of soft parsing times.
    **Range**:
    N/A
  components.[N].n_hard_parse
    integer    **Definition**:
    Number of hard parsing times.
    **Range**:
    N/A
  components.[N].query_plan
    string    **Definition**:
    Execution plan.
    **Range**:
    N/A
  components.[N].n_returned_rows
    integer    **Definition**:
    Number of rows in the result set returned by the SELECT statement.
    **Range**:
    N/A
  components.[N].n_tuples_fetched
    integer    **Definition**:
    Number of rows randomly scanned.
    **Range**:
    N/A
  components.[N].n_tuples_returned
    integer    **Definition**:
    Number of rows sequentially scanned.
    **Range**:
    N/A
  components.[N].n_tuples_inserted
    integer    **Definition**:
    Number of rows inserted.
    **Range**:
    N/A
  components.[N].n_tuples_updated
    integer    **Definition**:
    Number of rows updated.
    **Range**:
    N/A
  components.[N].n_tuples_deleted
    integer    **Definition**:
    Number of rows deleted.
    **Range**:
    N/A
  components.[N].n_blocks_fetched
    integer    **Definition**:
    Number of buffer block access times.
    **Range**:
    N/A""
  components.[N].n_blocks_hit
    integer    **Definition**:
    Number of buffer block hits.
    **Range**:
    N/A
  components.[N].db_time
    integer    **Definition**:
    Valid DB time.
    **Range**:
    N/A
  components.[N].cpu_time
    integer    **Definition**:
    CPU time (unit: μs).
    **Range**:
    N/A
  components.[N].execution_time
    integer    **Definition**:
    Execution time in the executor (unit: μs).
    **Range**:
    N/A
  components.[N].parse_time
    integer    **Definition**:
    SQL parsing time (unit: μs).
    **Range**:
    N/A
  components.[N].plan_time
    integer    **Definition**:
    Execution time in the executor (unit: μs).
    **Range**:
    N/A
  components.[N].rewrite_time
    integer    **Definition**:
    SQL rewriting time (unit: μs).
    **Range**:
    N/A
  components.[N].pl_execution_time
    integer    **Definition**:
    Execution time of PL/pgSQL (unit: μs).
    **Range**:
    N/A
  components.[N].pl_compilation_time
    integer    **Definition**:
    Compilation time of PL/pgSQL (unit: μs).
    **Range**:
    N/A
  components.[N].data_io_time
    integer    **Definition**:
    I/O time (unit: μs).
    **Range**:
    N/A
  components.[N].lock_count
    integer    **Definition**:
    Number of locks acquired.
    **Range**:
    N/A
  components.[N].lock_time
    integer    **Definition**:
    Time required for acquiring locks.
    **Range**:
    N/A
  components.[N].lock_wait_count
    integer    **Definition**:
    Number of lock waits.
    **Range**:
    N/A
  components.[N].lock_wait_time
    integer    **Definition**:
    Lock wait time.
    **Range**:
    N/A
  components.[N].details
    string    **Definition**:
    Details.
    **Range**:
    N/A
  components.[N].is_slow_sql
    boolean    **Definition**:
    Whether the SQL statement is slow.
    **Range**:
    N/A
  components.[N].advise
    string    **Definition**:
    Risk information that may cause the SQL statement to be slow.
    **Range**:
    N/A
  components.[N].finish_status
    string    **Definition**:
    Statement completion status.
    **Range**:
    N/A
  components.[N].net_send_info
    string    **Definition**:
    Physical connection send status.
    **Range**:
    N/A
  components.[N].net_recv_info
    string    **Definition**:
    Physical connection receive status.
    **Range**:
    N/A
  components.[N].net_stream_send_info
    string    **Definition**:
    Logical connection send status.
    **Range**:
    N/A
  components.[N].net_stream_recv_info
    string    **Definition**:
    Logical connection receive status.
    **Range**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "components": [
    {
      "advise": "",
      "application_name": "cm_agent",
      "client_addr": "127.0.0.1",
      "client_port": "57386",
      "component_id": "cn_5001",
      "cpu_time": 399,
      "data_io_time": 0,
      "db_name": "postgres",
      "db_time": 462,
      "details": "{\"totalLen\":137,\"version\":2,\"events\":[{\"type\":\"IO\",\"name\":\"BufHashTableSearch\",\"duration\":5},{\"type\":\"STATE\",\"name\":\"flush data\",\"duration\":23},{\"type\":\"STATE\",\"name\":\"wait xact start command\",\"duration\":26},{\"type\":\"STATE\",\"name\":\"wait xact commit command\",\"duration\":29}]}",
      "execution_time": 0,
      "finish_status": "normal",
      "finish_time": "2025-09-10 02:01:44 +0000",
      "is_slow_sql": true,
      "lock_count": 3,
      "lock_time": 0,
      "lock_wait_count": 0,
      "lock_wait_time": 0,
      "n_blocks_fetched": 0,
      "n_blocks_hit": 0,
      "n_hard_parse": 0,
      "n_returned_rows": 0,
      "n_soft_parse": 0,
      "n_tuples_deleted": 0,
      "n_tuples_fetched": 0,
      "n_tuples_inserted": 0,
      "n_tuples_returned": 0,
      "n_tuples_updated": 0,
      "net_recv_info": "{\"time\":47, \"n_calls\":2, \"size\":53}",
      "net_send_info": "{\"time\":30, \"n_calls\":2, \"size\":84}",
      "net_stream_recv_info": "{\"time\":0, \"n_calls\":0, \"size\":0}",
      "net_stream_send_info": "{\"time\":0, \"n_calls\":0, \"size\":0}",
      "origin_node": "1120683504",
      "parent_sql_id": "0",
      "parse_time": 9,
      "pl_compilation_time": 0,
      "pl_execution_time": 0,
      "plan_time": 0,
      "query": "SET query_dop = 1;",
      "query_plan": "",
      "rewrite_time": 0,
      "schema_name": "\"$user\",public",
      "session_id": "139890949678656",
      "slow_query_threshold": "0",
      "sql": "",
      "sql_exec_id": "72620543998347760",
      "sql_id": "2892486021",
      "start_time": "2025-09-10 02:01:44 +0000",
      "thread_id": "139890949678656",
      "trace_id": "",
      "transaction_id": "0",
      "username": "rdsAdmin"
    }
  ],
  "trace_statistics": {
    "cpu_time": 399,
    "db_time": 462,
    "delete_rows": 0,
    "execution_time": 0,
    "hit_rate": 0,
    "insert_rows": 0,
    "io_time": 0,
    "scan_rows": 0,
    "total_time": null,
    "update_rows": 0
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

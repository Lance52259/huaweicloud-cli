# ShowDeadLockAnalysisResult

Query deadlock log analysis result

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/dead-lock-analysis`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID
  --dead_lock_id
    required    string    query    Deadlock unique identifier
  --job_id
    optional    string    query    Deadlock analysis task unique identifier
  --limit
    optional    integer    query    Number of items returned per request
  --offset
    optional    integer    query    Offset
  --transaction_id
    optional    string    query    Transaction ID
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS ShowDeadLockAnalysisResult --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ShowDeadLockAnalysisResult --skeleton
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
    "dead_lock_id": "value",
    "job_id": "value",
    "limit": 1,
    "offset": 1,
    "transaction_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS ShowDeadLockAnalysisResult --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  dead_lock_id
    string    Deadlock unique identifier
  job_id
    string    Analysis task ID
  status
    string    Analysis task status
  sql_insight_job_id
    integer    SQL insight task ID
  transaction_id
    string    Queried transaction ID
  total
    integer    Total number of SQL records under this transaction
  sql_list.[N].sql
    string    SQL statement
  sql_list.[N].occurrence_time
    integer    Occurrence time
  sql_list.[N].query_time
    integer    Execution time in milliseconds
  sql_list.[N].transaction_id
    string    Transaction ID
  sql_list.[N].sql_template_id
    string    Template ID
  sql_list.[N].node_id
    string    Node ID
  sql_list.[N].db_user
    string    Username
  sql_list.[N].database
    string    Database
  sql_list.[N].client
    string    Client IP
  sql_list.[N].sql_type
    string    SQL type
  sql_list.[N].status
    integer    Execution status
  sql_list.[N].error_no
    integer    Error code
  sql_list.[N].rows_affected
    integer    Rows affected
  sql_list.[N].rows_sent
    integer    Rows sent
  sql_list.[N].lock_time
    integer    Lock wait time in milliseconds
  sql_list.[N].rows_examined
    integer    Rows examined
  sql_list.[N].session_id
    string    Thread ID
  sql_list.[N].cpu_time
    integer    CPU time (us)
  sql_list.[N].send_bytes
    integer    Network send bytes
  sql_list.[N].query_tables
    string    All table names in the query
  sql_list.[N].innodb_io_read_bytes
    integer    Physical I/O read bytes
  sql_list.[N].innodb_io_read
    integer    Physical I/O read count
  sql_list.[N].innodb_io_read_wait
    integer    Physical I/O read wait time (ms)
  sql_list.[N].innodb_lock_wait
    integer    Physical I/O read wait time (ms)
  sql_list.[N].innodb_queue_wait
    integer    Row lock wait time (ms)
  transaction_ids.[N]
    array<string>    Transaction ID list parsed from the deadlock event
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "dead_lock_id": "58e779185a2547509bd0f314a0dbb860in07_4a6f23f4be254776a4f7d3bc22ee9b7dno07_1781230862000",
  "job_id": "d4e9dc05-92d9-493a-9dbf-7aadd30c0457",
  "sql_insight_job_id": 1789,
  "sql_list": [
    "string"
  ],
  "status": "completed",
  "total": 5,
  "transaction_id": "136241",
  "transaction_ids": [
    "136241",
    "136242",
    "136238",
    "136239",
    "136240"
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# ShowMetaLockSnapshot

Query metadata locks snapshot

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/connections/{{connection_id}}/instance/query-meta-lock-snapshot`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --connection_id
    required    string    path    Connection ID
  --id
    required    integer    query    Metadata lock Snapshot ID
  --db_name
    optional    string    query    Database name
  --lock_status
    optional    string    query    Lock status
  --lock_type
    optional    string    query    Lock type
  --table_name
    optional    string    query    Table name
  --thread_id
    optional    string    query    Thread ID
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS ShowMetaLockSnapshot --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ShowMetaLockSnapshot --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "connection_id": "value",
    "project_id": "value"
  },
  "query": {
    "db_name": "value",
    "id": 1,
    "lock_status": "value",
    "lock_type": "value",
    "table_name": "value",
    "thread_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS ShowMetaLockSnapshot --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  infos.[N].lock_id
    string    MDL lock ID
  infos.[N].thread_id
    string    Thread ID
  infos.[N].lock_status
    string    MDLLock status
  infos.[N].lock_mode
    string    MDL lock mode
  infos.[N].lock_type
    string    MDL lock type
  infos.[N].lock_duration
    string    MDL lock duration
  infos.[N].table_schema
    string    Database table schema Information
  infos.[N].table_name
    string    Table name
  infos.[N].user
    string    User name
  infos.[N].time
    string    MDLLock wait time
  infos.[N].block_number
    integer    MDL block number
  infos.[N].wait_number
    integer    MDL wait number
  infos.[N].host
    string    Host
  infos.[N].db_name
    string    Database name
  infos.[N].command
    string    MDL lock SQL
  infos.[N].state
    string    Status
  infos.[N].info
    string    Extra Information
  infos.[N].sql_limit_rule
    string    Associated SQL throttling rule
  infos.[N].trx_exec_time
    string    Transaction execution time
  infos.[N].block_process_info.[N].id
    string    Session ID
  infos.[N].block_process_info.[N].user
    string    User
  infos.[N].block_process_info.[N].host
    string    IP and port of the connection database
  infos.[N].block_process_info.[N].db
    string    Database
  infos.[N].block_process_info.[N].command
    string    Currently executing command
  infos.[N].block_process_info.[N].time
    string    Session runtime
  infos.[N].block_process_info.[N].state
    string    Execution status
  infos.[N].block_process_info.[N].info
    string    Executed SQL
  infos.[N].block_process_info.[N].trx_duration
    string    Transaction duration
  infos.[N].wait_process_info.[N].id
    string    Session ID
  infos.[N].wait_process_info.[N].user
    string    User
  infos.[N].wait_process_info.[N].host
    string    IP and port of the connection database
  infos.[N].wait_process_info.[N].db
    string    Database
  infos.[N].wait_process_info.[N].command
    string    Currently executing command
  infos.[N].wait_process_info.[N].time
    string    Session runtime
  infos.[N].wait_process_info.[N].state
    string    Execution status
  infos.[N].wait_process_info.[N].info
    string    Executed SQL
  infos.[N].wait_process_info.[N].trx_duration
    string    Transaction duration
  count
    integer    MDL lock Total count
  wait_lock_count
    integer    Number of sessions waiting for locks
  hold_lock_count
    integer    Number of sessions holding locks
  time_greater_than_count
    integer    Number of sessions waiting for lock time greater than threshold
  lock_wait_threshold_second
    integer    MDLLock wait time threshold
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

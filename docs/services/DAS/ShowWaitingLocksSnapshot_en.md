# ShowWaitingLocksSnapshot

Query InnoDB lock wait snapshot

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/connections/{{connection_id}}/instance/query-waiting-locks-snapshot`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --connection_id
    required    string    path    Connection ID
  --id
    required    integer    query    InnoDB lock wait Snapshot ID
```

## Examples

```bash
hcloud DAS ShowWaitingLocksSnapshot --cli-profile=profileName --project_id=value --connection_id=value --id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  trx.[N].trx_id
    string    Transaction ID
  trx.[N].trx_state
    string    Transaction Status
  trx.[N].trx_started
    string    Transaction Start time
  trx.[N].trx_started_timestamp
    integer    Transaction Start time
  trx.[N].trx_requested_lock_id
    string    ID of the lock currently being waited for by the transaction
  trx.[N].trx_wait_started
    string    Transaction start wait time
  trx.[N].trx_wait_started_timestamp
    integer    Transaction start wait time
  trx.[N].trx_weight
    string    Transaction weight
  trx.[N].trx_mysql_thread_id
    string    Session ID
  trx.[N].trx_query
    string    SQL statement currently being executed by the transaction
  trx.[N].trx_operation_state
    string    Current operation status of the transaction
  trx.[N].trx_tables_in_use
    string    Number of tables used in the SQL currently executed by this transaction
  trx.[N].trx_tables_locked
    string    Number of row locks in the currently executed SQL
  trx.[N].trx_lock_structs
    string    Number of locks retained by the transaction
  trx.[N].trx_lock_memory_bytes
    string    Memory size locked by the transaction
  trx.[N].trx_rows_locked
    string    Number of row records locked by the transaction
  trx.[N].trx_rows_modified
    string    Number of rows changed by the transaction
  trx.[N].trx_concurrency_tickets
    string    Transaction invoice count
  trx.[N].trx_isolation_level
    string    Transaction isolation level
  lock_waits_infos.[N]
    array<object>    InnoDB lock waits Information
  wait_lock_count
    integer    Number of sessions waiting for locks
  hold_lock_count
    integer    Number of sessions holding locks
  time_greater_than_count
    integer    Number of sessions waiting for lock time greater than threshold
  lock_wait_threshold_second
    integer    InnoDBLock wait time threshold
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

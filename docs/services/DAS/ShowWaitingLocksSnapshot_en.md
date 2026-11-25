# ShowWaitingLocksSnapshot

Query InnoDB lock wait snapshot

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/connections/{{connection_id}}/instance/query-waiting-locks-snapshot`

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
    required    integer    query    InnoDB lock wait Snapshot ID
```

## Examples

```bash
hcloud DAS ShowWaitingLocksSnapshot --cli-profile=profileName --project_id=value --connection_id=value --id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
  trx.[N].trx_unique_checks
    string    Whether the identifier for the uniqueness check is enabled
  trx.[N].trx_foreign_key_checks
    string    Check if the foreign key is enabled
  trx.[N].trx_last_foreign_key_error
    string    The last foreign key error message
  trx.[N].trx_adaptive_hash_latched
    string    An identifier indicating whether the adaptive hash index is locked by the current transaction
  trx.[N].trx_adaptive_hash_timeout
    string    Whether to immediately abandon the search for the LATCH identifier for the adaptive hash index
  trx.[N].wait_locks.[N].lock_id
    string    Lock ID
  trx.[N].wait_locks.[N].lock_trx_id
    string    Transaction ID
  trx.[N].wait_locks.[N].lock_mode
    string    Lock mode. The value can be **S[,GAP]**, **X[,GAP]**, **IS[,GAP]**, **IX[,GAP]**, **AUTO_INC**, or **UNKNOWN**.
  trx.[N].wait_locks.[N].lock_type
    string    Lock type. The value can be **RECORD** or **TABLE** **RECORD** indicates a row lock and **TABLE** indicates a table lock.
  trx.[N].wait_locks.[N].lock_table
    string    Tables that have been locked or contain locked records
  trx.[N].wait_locks.[N].lock_index
    string    Index that has been locked if **lock_type** is **RECORD**. If **lock_type** is **Table**, **null** is returned.
  trx.[N].wait_locks.[N].lock_space
    string    Index that has been locked if **lock_type** is **RECORD**. If **lock_type** is **Table**, **null** is returned.
  trx.[N].wait_locks.[N].lock_page
    string    Page number that has been locked if **lock_type** is **RECORD**. If **lock_type** is **Table**, **null** is returned.
  trx.[N].wait_locks.[N].lock_rec
    string    Heap number of the locked record if **lock_type** is **RECORD**. If **lock_type** is **Table**, **null** is returned.
  trx.[N].wait_locks.[N].lock_data
    string    Primary key locked by the transaction. If **lock_type** is **Table**, **null** is returned.
  trx.[N].hold_locks.[N].lock_id
    string    Lock ID
  trx.[N].hold_locks.[N].lock_trx_id
    string    Transaction ID
  trx.[N].hold_locks.[N].lock_mode
    string    Lock mode. The value can be **S[,GAP]**, **X[,GAP]**, **IS[,GAP]**, **IX[,GAP]**, **AUTO_INC**, or **UNKNOWN**.
  trx.[N].hold_locks.[N].lock_type
    string    Lock type. The value can be **RECORD** or **TABLE** **RECORD** indicates a row lock and **TABLE** indicates a table lock.
  trx.[N].hold_locks.[N].lock_table
    string    Tables that have been locked or contain locked records
  trx.[N].hold_locks.[N].lock_index
    string    Index that has been locked if **lock_type** is **RECORD**. If **lock_type** is **Table**, **null** is returned.
  trx.[N].hold_locks.[N].lock_space
    string    Index that has been locked if **lock_type** is **RECORD**. If **lock_type** is **Table**, **null** is returned.
  trx.[N].hold_locks.[N].lock_page
    string    Page number that has been locked if **lock_type** is **RECORD**. If **lock_type** is **Table**, **null** is returned.
  trx.[N].hold_locks.[N].lock_rec
    string    Heap number of the locked record if **lock_type** is **RECORD**. If **lock_type** is **Table**, **null** is returned.
  trx.[N].hold_locks.[N].lock_data
    string    Primary key locked by the transaction. If **lock_type** is **Table**, **null** is returned.
  lock_waits_infos.[N].requesting_trx_id
    string    Requesting trx id
  lock_waits_infos.[N].requested_lock_id
    string    Requested lock id
  lock_waits_infos.[N].blocking_trx_id
    string    Blocking trx id
  lock_waits_infos.[N].blocking_lock_id
    string    Blocking lock id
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

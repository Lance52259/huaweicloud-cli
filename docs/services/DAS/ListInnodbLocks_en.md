# ListInnodbLocks

This API is used to query InnoDB lock waits.
Only MySQL instances are supported.

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/innodb-locks`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language
  --instance_id
    required    string    path    Instance ID
  --db_user_id
    required    string    query    Database user ID, that is, ID of a connection established between the database account and the database. A database user ID is created by calling the API in 4.2.1 Registering a Database User.
```

## Examples

```bash
hcloud DAS ListInnodbLocks --cli-profile=profileName --project_id=value --instance_id=value --db_user_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  innodb_trx.[N].trx_id
    string    Transaction ID
  innodb_trx.[N].trx_state
    string    Transaction status
  innodb_trx.[N].trx_started
    string    Start time of the transaction
  innodb_trx.[N].trx_wait_started
    string    Time when the transaction wait was started
  innodb_trx.[N].trx_mysql_thread_id
    string    Session ID, same as the ID returned by the ListProcesses API
  innodb_trx.[N].trx_query
    string    SQL statement executed by the transaction
  innodb_trx.[N].trx_tables_locked
    string    Number of tables with row locks
  innodb_trx.[N].trx_rows_locked
    string    Number of rows locked (approximate)
  innodb_trx.[N].trx_rows_modified
    string    Number of rows inserted or modified by the transaction
  innodb_trx.[N].trx_isolation_level
    string    Isolation level
  innodb_trx.[N].innodb_wait_locks.[N].lock_id
    string    Lock ID
  innodb_trx.[N].innodb_wait_locks.[N].lock_trx_id
    string    Transaction ID
  innodb_trx.[N].innodb_wait_locks.[N].lock_mode
    string    Lock mode. The value can be **S[,GAP]**, **X[,GAP]**, **IS[,GAP]**, **IX[,GAP]**, **AUTO_INC**, or **UNKNOWN**.
  innodb_trx.[N].innodb_wait_locks.[N].lock_type
    string    Lock type. The value can be **RECORD** or **TABLE** **RECORD** indicates a row lock and **TABLE** indicates a table lock.
  innodb_trx.[N].innodb_wait_locks.[N].lock_table
    string    Tables that have been locked or contain locked records
  innodb_trx.[N].innodb_wait_locks.[N].lock_index
    string    Index that has been locked if **lock_type** is **RECORD**. If **lock_type** is **Table**, **null** is returned.
  innodb_trx.[N].innodb_wait_locks.[N].lock_space
    string    Index that has been locked if **lock_type** is **RECORD**. If **lock_type** is **Table**, **null** is returned.
  innodb_trx.[N].innodb_wait_locks.[N].lock_page
    string    Page number that has been locked if **lock_type** is **RECORD**. If **lock_type** is **Table**, **null** is returned.
  innodb_trx.[N].innodb_wait_locks.[N].lock_rec
    string    Heap number of the locked record if **lock_type** is **RECORD**. If **lock_type** is **Table**, **null** is returned.
  innodb_trx.[N].innodb_wait_locks.[N].lock_data
    string    Primary key locked by the transaction. If **lock_type** is **Table**, **null** is returned.
  innodb_trx.[N].innodb_hold_locks.[N].lock_id
    string    Lock ID
  innodb_trx.[N].innodb_hold_locks.[N].lock_trx_id
    string    Transaction ID
  innodb_trx.[N].innodb_hold_locks.[N].lock_mode
    string    Lock mode. The value can be **S[,GAP]**, **X[,GAP]**, **IS[,GAP]**, **IX[,GAP]**, **AUTO_INC**, or **UNKNOWN**.
  innodb_trx.[N].innodb_hold_locks.[N].lock_type
    string    Lock type. The value can be **RECORD** or **TABLE** **RECORD** indicates a row lock and **TABLE** indicates a table lock.
  innodb_trx.[N].innodb_hold_locks.[N].lock_table
    string    Tables that have been locked or contain locked records
  innodb_trx.[N].innodb_hold_locks.[N].lock_index
    string    Index that has been locked if **lock_type** is **RECORD**. If **lock_type** is **Table**, **null** is returned.
  innodb_trx.[N].innodb_hold_locks.[N].lock_space
    string    Index that has been locked if **lock_type** is **RECORD**. If **lock_type** is **Table**, **null** is returned.
  innodb_trx.[N].innodb_hold_locks.[N].lock_page
    string    Page number that has been locked if **lock_type** is **RECORD**. If **lock_type** is **Table**, **null** is returned.
  innodb_trx.[N].innodb_hold_locks.[N].lock_rec
    string    Heap number of the locked record if **lock_type** is **RECORD**. If **lock_type** is **Table**, **null** is returned.
  innodb_trx.[N].innodb_hold_locks.[N].lock_data
    string    Primary key locked by the transaction. If **lock_type** is **Table**, **null** is returned.
  innodb_lock_waits.[N].requesting_trx_id
    string    ID of the transaction that requests the lock
  innodb_lock_waits.[N].requested_lock_id
    string    ID of the lock requested
  innodb_lock_waits.[N].blocking_trx_id
    string    ID of the blocking transaction
  innodb_lock_waits.[N].blocking_lock_id
    string    ID of the blocking lock
  count
    integer    Number of transactions that hold or wait for a lock
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 2,
  "innodb_lock_waits": [
    {
      "blocking_lock_id": "1080882971:27750:3:2",
      "blocking_trx_id": "1080882971",
      "requested_lock_id": "1080883393:27750:3:2",
      "requesting_trx_id": "1080883393"
    }
  ],
  "innodb_trx": [
    {
      "innodb_hold_locks": [],
      "innodb_wait_locks": [
        {
          "lock_data": "0x0000005528EC",
          "lock_id": "1080883393:27750:3:2",
          "lock_index": "GEN_CLUST_INDEX",
          "lock_mode": "X",
          "lock_page": "3",
          "lock_rec": "2",
          "lock_space": "27750",
          "lock_table": "`abc`.`adfasdf`",
          "lock_trx_id": "1080883393",
          "lock_type": "RECORD"
        }
      ],
      "trx_id": "1080883393",
      "trx_isolation_level": "REPEATABLE READ",
      "trx_mysql_thread_id": "115602",
      "trx_query": "DELETE FROM adfasdf WHERE  id =1",
      "trx_rows_locked": "1",
      "trx_rows_modified": "0",
      "trx_started": "2021-01-14 18:49:26",
      "trx_state": "LOCK WAIT",
      "trx_tables_locked": "1",
      "trx_wait_started": "2021-01-14 18:49:26"
    },
    {
      "innodb_hold_locks": [
        {
          "lock_data": "0x0000005528EC",
          "lock_id": "1080882971:27750:3:2",
          "lock_index": "GEN_CLUST_INDEX",
          "lock_mode": "X",
          "lock_page": "3",
          "lock_rec": "2",
          "lock_space": "27750",
          "lock_table": "`abc`.`adfasdf`",
          "lock_trx_id": "1080882971",
          "lock_type": "RECORD"
        }
      ],
      "innodb_wait_locks": [],
      "trx_id": "1080882971",
      "trx_isolation_level": "REPEATABLE READ",
      "trx_mysql_thread_id": "115598",
      "trx_query": "DELETE FROM adfasdf WHERE  id =1",
      "trx_rows_locked": "1",
      "trx_rows_modified": "0",
      "trx_started": "2021-01-14 18:49:25",
      "trx_state": "LOCK WAIT",
      "trx_tables_locked": "1",
      "trx_wait_started": "2021-01-14 18:49:25"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

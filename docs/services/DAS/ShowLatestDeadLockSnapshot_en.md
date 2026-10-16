# ShowLatestDeadLockSnapshot

Retrieve detailed information about a deadlock snapshot

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/connections/{{connection_id}}/instance/show-latestdeadlock-snapshot`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language preference
  --connection_id
    required    string    path    Connection ID
  --id
    required    integer    query    Deadlock ID
```

## Examples

```bash
hcloud DAS ShowLatestDeadLockSnapshot --cli-profile=profileName --project_id=value --connection_id=value --id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  mysql_dead_lock.raw
    string    Raw, unparsed MySQL deadlock log text
  mysql_dead_lock.time
    string    Date and time when the deadlock occurred
  mysql_dead_lock.happen_time
    integer    Unix timestamp (in milliseconds) of when the deadlock occurred
  mysql_dead_lock.rollback_trx_id
    string    When MySQL detects a deadlock, it automatically selects a transaction to roll back (typically the one with the lowest cost)
  mysql_dead_lock.mysql_transactions.[N].table
    string    Specific table involved in the transaction
  mysql_dead_lock.mysql_transactions.[N].sql
    string    SQL statement currently executing or most recently executed
  mysql_dead_lock.mysql_transactions.[N].session_id
    string    Session ID
  mysql_dead_lock.mysql_transactions.[N].thread_id
    string    Thread ID
  mysql_dead_lock.mysql_transactions.[N].request_type
    string    Request type
  mysql_dead_lock.mysql_transactions.[N].transaction_id
    string    Internal transaction ID
  mysql_dead_lock.mysql_transactions.[N].waiting_lock
    string    Detailed description of the lock the transaction is waiting for
  mysql_dead_lock.mysql_transactions.[N].waiting_lock_index
    string    Index of the table for the waiting lock
  mysql_dead_lock.mysql_transactions.[N].waiting_lock_type
    string    Specific type of the waiting lock
  mysql_dead_lock.mysql_transactions.[N].holding_lock
    string    Detailed description of the lock currently held by the transaction
  mysql_dead_lock.mysql_transactions.[N].holding_lock_index
    string    Index of the table for the held lock
  mysql_dead_lock.mysql_transactions.[N].holding_lock_type
    string    Specific type of the held lock (X for exclusive lock, rec for record lock)
  find_lock
    boolean    Indicates whether the system successfully detected a deadlock event
  happen_time
    integer    Unix timestamp of when the deadlock occurred
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "find_lock": true,
  "happen_time": 1752111106000,
  "mysql_dead_lock": {
    "happen_time": 1752111106000,
    "mysql_transactions": [
      {
        "holding_lock": "index PRIMARY of table `yyj_das_test`.`test1` trx id 70996 lock_mode X locks rec but not gap",
        "holding_lock_index": "PRIMARY",
        "holding_lock_type": "X locks rec but not gap",
        "request_type": "statistics",
        "session_id": "96576368",
        "sql": "SELECT *\nFROM test1\nWHERE id = 2\nLIMIT 0, 50\nFOR UPDATE",
        "table": "`yyj_das_test`.`test1`",
        "thread_id": "20200294",
        "transaction_id": "70996",
        "waiting_lock": "index PRIMARY of table `yyj_das_test`.`test1` trx id 70996 lock_mode X locks rec but not gap waiting",
        "waiting_lock_index": "PRIMARY",
        "waiting_lock_type": "X locks rec but not gap waiting"
      },
      {
        "holding_lock": "index PRIMARY of table `yyj_das_test`.`test1` trx id 70997 lock_mode X locks rec but not gap",
        "holding_lock_index": "PRIMARY",
        "holding_lock_type": "X locks rec but not gap",
        "request_type": "statistics",
        "session_id": "96576422",
        "sql": "SELECT *\nFROM test1\nWHERE id = 1\nLIMIT 0, 50\nFOR UPDATE",
        "table": "`yyj_das_test`.`test1`",
        "thread_id": "20200308",
        "transaction_id": "70997",
        "waiting_lock": "index PRIMARY of table `yyj_das_test`.`test1` trx id 70997 lock_mode X locks rec but not gap waiting",
        "waiting_lock_index": "PRIMARY",
        "waiting_lock_type": "X locks rec but not gap waiting"
      }
    ],
    "raw": "2025-07-10 09:31:46 140522909734656\n*** (1) TRANSACTION:\nTRANSACTION 70996, ACTIVE 12 sec starting index read\nmysql tables in use 1, locked 1\nLOCK WAIT 3 lock struct(s), heap size 1128, 2 row lock(s)\nMySQL thread id 20200294, OS thread handle 140522684937984, query id 96576368 100.125.13.72 root statistics\nSELECT *\nFROM test1\nWHERE id = 2\nLIMIT 0, 50\nFOR UPDATE\n\n*** (1) HOLDS THE LOCK(S):\nRECORD LOCKS space id 8 page no 4 n bits 72 index PRIMARY of table `yyj_das_test`.`test1` trx id 70996 lock_mode X locks rec but not gap\nRecord lock, heap no 2 PHYSICAL RECORD: n_fields 4; compact format; info bits 0\n 0: len 4; hex 00000001; asc     ;;\n 1: len 6; hex 000000002315; asc     # ;;\n 2: len 7; hex 020000012603ce; asc     \u0026  ;;\n 3: len 4; hex 0000002a; asc    *;;\n\n\n*** (1) WAITING FOR THIS LOCK TO BE GRANTED:\nRECORD LOCKS space id 8 page no 4 n bits 72 index PRIMARY of table `yyj_das_test`.`test1` trx id 70996 lock_mode X locks rec but not gap waiting\nRecord lock, heap no 3 PHYSICAL RECORD: n_fields 4; compact format; info bits 0\n 0: len 4; hex 00000002; asc     ;;\n 1: len 6; hex 000000002315; asc     # ;;\n 2: len 7; hex 020000012603f1; asc     \u0026  ;;\n 3: len 4; hex 0000001f; asc     ;;\n\n\n*** (2) TRANSACTION:\nTRANSACTION 70997, ACTIVE 8 sec starting index read\nmysql tables in use 1, locked 1\nLOCK WAIT 3 lock struct(s), heap size 1128, 2 row lock(s)\nMySQL thread id 20200308, OS thread handle 140521527826176, query id 96576422 100.125.13.72 root statistics\nSELECT *\nFROM test1\nWHERE id = 1\nLIMIT 0, 50\nFOR UPDATE\n\n*** (2) HOLDS THE LOCK(S):\nRECORD LOCKS space id 8 page no 4 n bits 72 index PRIMARY of table `yyj_das_test`.`test1` trx id 70997 lock_mode X locks rec but not gap\nRecord lock, heap no 3 PHYSICAL RECORD: n_fields 4; compact format; info bits 0\n 0: len 4; hex 00000002; asc     ;;\n 1: len 6; hex 000000002315; asc     # ;;\n 2: len 7; hex 020000012603f1; asc     \u0026  ;;\n 3: len 4; hex 0000001f; asc     ;;\n\n\n*** (2) WAITING FOR THIS LOCK TO BE GRANTED:\nRECORD LOCKS space id 8 page no 4 n bits 72 index PRIMARY of table `yyj_das_test`.`test1` trx id 70997 lock_mode X locks rec but not gap waiting\nRecord lock, heap no 2 PHYSICAL RECORD: n_fields 4; compact format; info bits 0\n 0: len 4; hex 00000001; asc     ;;\n 1: len 6; hex 000000002315; asc     # ;;\n 2: len 7; hex 020000012603ce; asc     \u0026  ;;\n 3: len 4; hex 0000002a; asc    *;;\n\n*** WE ROLL BACK TRANSACTION (2)",
    "rollback_trx_id": "(2)",
    "time": "2025-07-10 09:31:46"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

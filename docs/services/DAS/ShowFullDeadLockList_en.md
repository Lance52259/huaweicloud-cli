# ShowFullDeadLockList

Get comprehensive deadlock records

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/show-fulldeadlock-list`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language preference
  --instance_id
    required    string    path    Instance ID
  --end_at
    required    integer    query    End timestamp (in milliseconds)
  --start_at
    required    integer    query    Start timestamp (in milliseconds)
  --page_num
    optional    integer    query    Current page number
  --page_size
    optional    integer    query    size of items per page
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS ShowFullDeadLockList --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ShowFullDeadLockList --skeleton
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
    "end_at": 1,
    "page_num": 1,
    "page_size": 1,
    "start_at": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS ShowFullDeadLockList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number of deadlocks
  full_deadlock_list.[N].happen_time
    integer    Unix timestamp (in milliseconds) when the deadlock occurred
  full_deadlock_list.[N].mysql_deadlock.raw
    string    Detailed deadlock information
  full_deadlock_list.[N].mysql_deadlock.happen_time
    integer    Unix timestamp (in milliseconds) when the deadlock occurred
  full_deadlock_list.[N].mysql_deadlock.rollback_trx_id
    string    When MySQL InnoDB detects a deadlock, it automatically selects and rolls back one transaction to break the deadlock.
  full_deadlock_list.[N].mysql_deadlock.mysql_transactions.[N].table
    string    Table name
  full_deadlock_list.[N].mysql_deadlock.mysql_transactions.[N].sql
    string    Specific SQL statement
  full_deadlock_list.[N].mysql_deadlock.mysql_transactions.[N].session_id
    string    Session ID
  full_deadlock_list.[N].mysql_deadlock.mysql_transactions.[N].thread_id
    string    Thread ID
  full_deadlock_list.[N].mysql_deadlock.mysql_transactions.[N].request_type
    string    Request type
  full_deadlock_list.[N].mysql_deadlock.mysql_transactions.[N].transaction_id
    string    Internal transaction ID
  full_deadlock_list.[N].mysql_deadlock.mysql_transactions.[N].waiting_lock
    string    Description of the lock the transaction is waiting for
  full_deadlock_list.[N].mysql_deadlock.mysql_transactions.[N].waiting_lock_index
    string    Index the lock applies to
  full_deadlock_list.[N].mysql_deadlock.mysql_transactions.[N].waiting_lock_type
    string    Type of lock
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "full_deadlock_list": [
    {
      "happen_time": 1752111106615,
      "mysql_deadlock": {
        "happen_time": 1752111106615,
        "mysql_transactions": [
          {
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
        "raw": "Transactions deadlock detected, dumping detailed information.\n*** (1) TRANSACTION: \nTRANSACTION 70996, ACTIVE 12 sec starting index read\nmysql tables in use 1, locked 1\nLOCK WAIT 3 lock struct(s), heap size 1128, 2 row lock(s)\nMySQL thread id 20200294, OS thread handle 140522684937984, query id 96576368 100.*.*.* root statistics\nSELECT *\nFROM test1\nWHERE id = 2\nLIMIT 0, 50\nFOR UPDATE\n*** (1) HOLDS THE LOCK(S): \nRECORD LOCKS space id 8 page no 4 n bits 72 index PRIMARY of table `yyj_das_test`.`test1` trx id 70996 lock_mode X locks rec but not gap\nRecord lock, heap no 2 PHYSICAL RECORD: n_fields 4; compact format; info bits 0\n 0: len 4; hex 00000001; asc     ;;\n 1: len 6; hex 000000002315; asc     # ;;\n 2: len 7; hex 020000012603ce; asc     \u0026  ;;\n 3: len 4; hex 0000002a; asc    *;;\n*** (1) WAITING FOR THIS LOCK TO BE GRANTED: \nRECORD LOCKS space id 8 page no 4 n bits 72 index PRIMARY of table `yyj_das_test`.`test1` trx id 70996 lock_mode X locks rec but not gap waiting\nRecord lock, heap no 3 PHYSICAL RECORD: n_fields 4; compact format; info bits 0\n 0: len 4; hex 00000002; asc     ;;\n 1: len 6; hex 000000002315; asc     # ;;\n 2: len 7; hex 020000012603f1; asc     \u0026  ;;\n 3: len 4; hex 0000001f; asc     ;;\n*** (2) TRANSACTION: \nTRANSACTION 70997, ACTIVE 8 sec starting index read\nmysql tables in use 1, locked 1\nLOCK WAIT 3 lock struct(s), heap size 1128, 2 row lock(s)\nMySQL thread id 20200308, OS thread handle 140521527826176, query id 96576422 100.*.*.* root statistics\nSELECT *\nFROM test1\nWHERE id = 1\nLIMIT 0, 50\nFOR UPDATE\n*** (2) HOLDS THE LOCK(S): \nRECORD LOCKS space id 8 page no 4 n bits 72 index PRIMARY of table `yyj_das_test`.`test1` trx id 70997 lock_mode X locks rec but not gap\nRecord lock, heap no 3 PHYSICAL RECORD: n_fields 4; compact format; info bits 0\n 0: len 4; hex 00000002; asc     ;;\n 1: len 6; hex 000000002315; asc     # ;;\n 2: len 7; hex 020000012603f1; asc     \u0026  ;;\n 3: len 4; hex 0000001f; asc     ;;\n*** (2) WAITING FOR THIS LOCK TO BE GRANTED: \nRECORD LOCKS space id 8 page no 4 n bits 72 index PRIMARY of table `yyj_das_test`.`test1` trx id 70997 lock_mode X locks rec but not gap waiting\nRecord lock, heap no 2 PHYSICAL RECORD: n_fields 4; compact format; info bits 0\n 0: len 4; hex 00000001; asc     ;;\n 1: len 6; hex 000000002315; asc     # ;;\n 2: len 7; hex 020000012603ce; asc     \u0026  ;;\n 3: len 4; hex 0000002a; asc    *;;\n*** WE ROLL BACK TRANSACTION (2)\n",
        "rollback_trx_id": "(2)"
      }
    }
  ],
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# ListMetadataLocks

This API is used to query metadata locks.
Only MySQL instances are supported.

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/metadata-locks`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language
  --instance_id
    required    string    path    Instance ID
  --db_user_id
    required    string    query    Database user ID, that is, ID of a connection established between the database account and the database. A database user ID is created by calling the API in 4.2.1 Registering a Database User.
  --database
    optional    string    query    Database name
  --table
    optional    string    query    Table name
  --thread_id
    optional    string    query    Session ID
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS ListMetadataLocks --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ListMetadataLocks --skeleton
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
    "database": "value",
    "db_user_id": "value",
    "table": "value",
    "thread_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS ListMetadataLocks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  metadata_locks.[N].thread_id
    string    Session ID
  metadata_locks.[N].lock_status
    string    Lock status. The value can be **PENDING** (lock wait) or **GRANTED** (held lock).
  metadata_locks.[N].lock_mode
    string    Metadata lock (MDL) mode. The value can be **MDL_SHARED**, **MDL_EXCLUSIVE**, **MDL_SHARED_READ**, or **MDL_SHARED_WRITE**.
  metadata_locks.[N].lock_type
    string    Lock type. The value can be **Table metadata lock**, **Schema metadata lock**, **Tablespace lock**, or **Global read lock**.
  metadata_locks.[N].lock_duration
    string    Lock scope. The value can be **MDL_STATEMENT** (statement-level), **MDL_TRANSACTION** (transaction level), or **MDL_EXPLICIT** (global).
  metadata_locks.[N].table_schema
    string    Database where the lock exists. This field is left blank for some global read metadata locks.
  metadata_locks.[N].table_name
    string    Table name
  metadata_locks.[N].user
    string    User
  metadata_locks.[N].time
    string    Time
  metadata_locks.[N].host
    string    Host
  metadata_locks.[N].database
    string    Database that the session belongs to
  metadata_locks.[N].command
    string    Command
  metadata_locks.[N].state
    string    Status
  metadata_locks.[N].sql
    string    SQL statement
  metadata_locks.[N].trx_exec_time
    string    Transaction execution time
  metadata_locks.[N].block_process.[N].id
    string    Instance ID
  metadata_locks.[N].block_process.[N].user
    string    User
  metadata_locks.[N].block_process.[N].host
    string    Host
  metadata_locks.[N].block_process.[N].database
    string    Database
  metadata_locks.[N].block_process.[N].command
    string    Command
  metadata_locks.[N].block_process.[N].time
    string    Session duration
  metadata_locks.[N].block_process.[N].state
    string    Status
  metadata_locks.[N].block_process.[N].sql
    string    SQL statement
  metadata_locks.[N].block_process.[N].trx_executed_time
    string    Transaction duration
  metadata_locks.[N].wait_process.[N].id
    string    Instance ID
  metadata_locks.[N].wait_process.[N].user
    string    User
  metadata_locks.[N].wait_process.[N].host
    string    Host
  metadata_locks.[N].wait_process.[N].database
    string    Database
  metadata_locks.[N].wait_process.[N].command
    string    Command
  metadata_locks.[N].wait_process.[N].time
    string    Session duration
  metadata_locks.[N].wait_process.[N].state
    string    Status
  metadata_locks.[N].wait_process.[N].sql
    string    SQL statement
  metadata_locks.[N].wait_process.[N].trx_executed_time
    string    Transaction duration
  count
    integer    Number of metadata locks
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "metadata_locks": [
    {
      "block_process": [],
      "command": "Sleep",
      "database": "test_zyr",
      "host": "das server",
      "lock_duration": "MDL_TRANSACTION",
      "lock_mode": "MDL_SHARED_READ",
      "lock_status": "GRANTED",
      "lock_type": "Table metadata lock",
      "sql": null,
      "state": "",
      "table_name": "test2",
      "table_schema": "test_zyr",
      "thread_id": "4096619",
      "time": "40",
      "trx_exec_time": "341",
      "user": "root",
      "wait_process": []
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

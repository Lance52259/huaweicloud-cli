# ShowDeadLockTopology

Get deadlock topology data

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/connections/{{connection_id}}/dead-lock-topology`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --connection_id
    required    string    path    Database user ID. The connection ID established by the user using a database account.
  --dead_lock_id
    required    string    query    Deadlock ID
```

## Examples

```bash
hcloud DAS ShowDeadLockTopology --cli-profile=profileName --project_id=value --connection_id=value --dead_lock_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  meta.dead_lock_id
    string    Deadlock unique identifier
  meta.instance_id
    string    Instance ID
  meta.project_id
    string    Project ID
  meta.occur_time
    integer    Deadlock occurrence time, Unix timestamp in milliseconds
  meta.total_transactions_in_cycle
    integer    Total number of transactions in the deadlock
  meta.total_transactions_returned
    integer    Actual number of transactions returned
  meta.truncated
    boolean    Whether truncated (only 10 transactions returned when >10)
  transactions.[N].transaction_id
    string    Transaction ID
  transactions.[N].thread_id
    integer    Session ID
  transactions.[N].rollback_target
    boolean    Whether it is rolled back or not
  transactions.[N].sql
    string    SQL Statement
  transactions.[N].table
    string    Table name of the operation
  transactions.[N].operator
    string    Operation Type
  transactions.[N].row_lock_count
    integer    Number of row locks
  transactions.[N].undo_log_entries
    integer    Number of undo log entries
  locks.[N].lock_id
    string    Unique ID of a lock node
  locks.[N].transaction_id
    string    Unique identifier of a transaction node
  locks.[N].index_name
    string    Index name
  locks.[N].lock_type
    string    Lock type
  locks.[N].lock_mode
    string    Lock mode
  locks.[N].lock_status
    string    Lock status
  locks.[N].space_id
    integer    Tablespace ID
  locks.[N].page_no
    integer    Page number
  locks.[N].heap_no
    integer    Heap number
  locks.[N].table_name
    string    Table name of the operation
  locks.[N].primary_key
    boolean    Is primary key index
  locks.[N].locked_data.[N].field_index
    integer    Field index
  locks.[N].locked_data.[N].hex
    string    Hexadecimal raw value
  locks.[N].locked_data.[N].decoded
    string    Decoded readable value
  locks.[N].locked_data.[N].column_name
    string    Column name
  locks.[N].unknown
    boolean    Whether unknown lock
  edges.[N].source
    string    Source node unique identifier
  edges.[N].target
    string    Target node unique identifier
  edges.[N].type
    string    Relationship type
  conflict_groups.[N].group_id
    string    Conflict group unique identifier
  conflict_groups.[N].waiting_lock_id
    string    Waiting lock node unique identifier
  conflict_groups.[N].granted_lock_id
    string    Granted lock node unique identifier
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "conflict_groups": [
    "string"
  ],
  "edges": [
    "string"
  ],
  "locks": [
    "string"
  ],
  "meta": "string",
  "transactions": [
    "string"
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

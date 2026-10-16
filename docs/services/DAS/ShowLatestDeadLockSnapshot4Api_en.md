# ShowLatestDeadLockSnapshot4Api

Query latest deadlock snapshot

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/connections/{{connection_id}}/instance/query-latest-dead-lock-snapshot`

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
    optional    integer    query    Deadlock ID
```

## Examples

```bash
hcloud DAS ShowLatestDeadLockSnapshot4Api --cli-profile=profileName --project_id=value --connection_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  find_lock
    boolean    Whether lock is found
  happen_time
    integer    Occurrence time (ms)
  mysql_dead_lock.raw
    string    Raw deadlock content
  mysql_dead_lock.happen_time
    integer    Occurrence time (ms)
  mysql_dead_lock.time
    string    Deal lock time
  mysql_dead_lock.rollback_trx_id
    string    Rollback Transaction ID
  mysql_dead_lock.mysql_transactions.[N].session_id
    string    Session ID
  mysql_dead_lock.mysql_transactions.[N].thread_id
    string    Thread ID
  mysql_dead_lock.mysql_transactions.[N].request_type
    string    Request type
  mysql_dead_lock.mysql_transactions.[N].transaction_id
    string    Transaction ID
  mysql_dead_lock.mysql_transactions.[N].table
    string    Involved table
  mysql_dead_lock.mysql_transactions.[N].waiting_lock
    string    Waiting for lock
  mysql_dead_lock.mysql_transactions.[N].waiting_lock_index
    string    Waiting for lock index name
  mysql_dead_lock.mysql_transactions.[N].waiting_lock_type
    string    Waiting for lock index type
  mysql_dead_lock.mysql_transactions.[N].holding_lock
    string    Holding lock
  mysql_dead_lock.mysql_transactions.[N].holding_lock_index
    string    Holding lock index
  mysql_dead_lock.mysql_transactions.[N].holding_lock_type
    string    Holding lock index type
  mysql_dead_lock.mysql_transactions.[N].sql
    string    SQL script
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

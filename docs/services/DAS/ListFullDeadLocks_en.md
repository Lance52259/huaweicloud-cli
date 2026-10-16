# ListFullDeadLocks

List full deadlocks

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/get-full-dead-lock-list`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID
  --end_at
    required    integer    query    End time（ms）
  --page_num
    required    integer    query    Current page
  --page_size
    required    integer    query    Page size
  --start_at
    required    integer    query    Start time（ms）
```

## Examples

1. Run `hcloud DAS ListFullDeadLocks --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ListFullDeadLocks --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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

```bash
hcloud DAS ListFullDeadLocks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  full_dead_lock_list.[N].happen_time
    integer    Occurrence time (ms)
  full_dead_lock_list.[N].dead_lock_id
    string    Deadlock ID
  full_dead_lock_list.[N].mysql_dead_lock.raw
    string    Raw deadlock content
  full_dead_lock_list.[N].mysql_dead_lock.happen_time
    integer    Occurrence time (ms)
  full_dead_lock_list.[N].mysql_dead_lock.rollback_trx_id
    string    Rollback Transaction ID
  full_dead_lock_list.[N].mysql_dead_lock.mysql_transactions.[N].session_id
    string    Session ID
  full_dead_lock_list.[N].mysql_dead_lock.mysql_transactions.[N].thread_id
    string    Thread ID
  full_dead_lock_list.[N].mysql_dead_lock.mysql_transactions.[N].request_type
    string    Request type
  full_dead_lock_list.[N].mysql_dead_lock.mysql_transactions.[N].transaction_id
    string    Transaction ID
  full_dead_lock_list.[N].mysql_dead_lock.mysql_transactions.[N].table
    string    Involved table
  full_dead_lock_list.[N].mysql_dead_lock.mysql_transactions.[N].waiting_lock
    string    Waiting for lock
  full_dead_lock_list.[N].mysql_dead_lock.mysql_transactions.[N].waiting_lock_index
    string    Waiting for lock index name
  full_dead_lock_list.[N].mysql_dead_lock.mysql_transactions.[N].waiting_lock_type
    string    Waiting for lock index type
  full_dead_lock_list.[N].mysql_dead_lock.mysql_transactions.[N].holding_lock
    string    Holding lock
  full_dead_lock_list.[N].mysql_dead_lock.mysql_transactions.[N].holding_lock_index
    string    Holding lock index
  full_dead_lock_list.[N].mysql_dead_lock.mysql_transactions.[N].holding_lock_type
    string    Holding lock index type
  full_dead_lock_list.[N].mysql_dead_lock.mysql_transactions.[N].sql
    string    SQL script
  total
    integer    Total count
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# ShowReplayProgress

This API is used to query the progress of a workload replay task.

- Service: DRS (DRS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/jobs/{{job_id}}/replay-progress`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --job_id
    required    string    path    Task ID.
```

## Examples

```bash
hcloud DRS ShowReplayProgress/v5 --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  progress
    integer    Replay progress percentage.
  parse_count
    integer    Total number of records to be parsed.
  replay_count
    integer    Total number of replay records.
  task_mode
    string    Migration mode.
  process_time
    integer    Migration time.
  transfer_status
    string    Migration status.
  max_time
    integer    Maximum replay time.
  min_time
    integer    Minimum replay time.
  now_time
    integer    Current replay time.
  min_export_time
    integer    Minimum time for replaying a report.
  max_export_time
    integer    Maximum time for replaying a report.
  replay_sql_now_list.[N].thread_id
    integer    Session ID.
  replay_sql_now_list.[N].created_at
    integer    Creation time.
  replay_sql_now_list.[N].modified_at
    integer    Modification time.
  replay_sql_now_list.[N].shard_id
    integer    Shard ID.
  replay_sql_now_list.[N].schema_name
    string    Schema name.
  replay_sql_now_list.[N].sql_statement
    string    SQL statement.
  replay_sql_now_list.[N].latency
    integer    Original duration.
  replay_sql_now_list.[N].execute_latency
    integer    Execution duration.
  replay_sql_now_list.[N].target_type
    string    Destination database type.
  replay_sql_now_list.[N].target_name
    string    Destination database ID.
  replay_sql_now_list.[N].status
    string    Replay status. The value can be:- **running**: The task is being executed.- **finish**: The task is complete.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "max_export_time": 1763626722000,
  "max_time": 1763499928000,
  "min_export_time": 1763625851000,
  "min_time": 1763447845000,
  "now_time": 1763499928000,
  "parse_count": 55956,
  "process_time": 1763017610325,
  "progress": 0,
  "remaining_time": 0,
  "replay_count": 55956,
  "replay_sql_now_list": [],
  "task_mode": "FULL_INCR_TRANS",
  "transfer_status": "REPLAY_FINISH"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DRS.10020000",
  "error_msg": "Incorrect parameter type."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

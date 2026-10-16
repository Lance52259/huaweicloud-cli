# ShowHealthCompareJobDetail

This API is used to query details about a health comparison task.

- Service: DRS (DRS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/jobs/{{job_id}}/health-compare-jobs/{{compare_job_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --compare_job_id
    required    string    path    ID of a comparison task.
  --job_id
    required    string    path    Task ID.
```

## Examples

```bash
hcloud DRS ShowHealthCompareJobDetail/v5 --cli-profile=profileName --project_id=value --compare_job_id=value --job_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    ID of a comparison task.
  type
    string    Comparison type.
    object_comparison: Object comparison.
    lines: Row comparison.
    account: Account-level comparison.
  start_time
    string    Start time (UTC), for example, 2024-04-03T08:00:01Z.
  end_time
    string    End time (UTC), for example, 2024-04-03T08:00:01Z.
  status
    string    Status of a comparison task. The value can be:
    - **RUNNING**: The task is being executed.
    - **WAITING_FOR_RUNNING**: The task is waiting to be started.
    - **SUCCESSFUL**: The task is complete.
    - **FAILED**: The task failed.
    - **CANCELLED**: The task is canceled.
    - **TIMEOUT_INTERRUPT**: The task timed out.
    - **FULL_DOING**: The full verification is in progress.
    - **INCRE_DOING**: The incremental verification in progress.
  job_name
    string    Task name.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "end_time": "2024-04-07T10:00:09Z",
  "id": "3bca29b5-419a-409d-a8d1-d892aa12bf53",
  "job_name": "DRS-7754",
  "start_time": "2024-04-07T10:00:01Z",
  "status": "SUCCESSFUL",
  "type": "lines,object_comparison"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DRS.10000001",
  "error_msg": "Failed."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

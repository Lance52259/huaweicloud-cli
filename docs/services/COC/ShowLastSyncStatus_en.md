# ShowLastSyncStatus

Check the latest synchronization status of cloud resources.

- Service: COC (COC)
- API Version: v1
- Request: `GET /v1/multicloud-resources/last-sync-status`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --vendor
    required    string    query    Yunguang Commercial Information
```

## Examples

```bash
hcloud COC ShowLastSyncStatus --cli-profile=profileName --vendor=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data.id
    string    task id
  data.status
    string    Synchronous state
  data.domain_id
    string    domain id
  data.job_name
    string    task name
  data.start_time
    string    Start time, in timestamp format
  data.end_time
    string    End time, in timestamp format
  data.cost
    integer    total time consumed by synchronized resources
  data.detail
    string    synchronized Resource Execution Result Details
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "cost": 148494,
    "detail": "{\"1189717491838014\":\"ak or sk verification failed.\",\"1954412127341504\":\"ak or sk verification failed.\",\"ddddddd\":\"ak or sk verification failed.\",\"dddddddddddd\":\"ak or sk verification failed.\"}",
    "domain_id": "dc2d76541f754d68a4c8d150262d92c2",
    "end_time": 1751050050996,
    "id": "80d6af1c-9e1b-46a3-8a04-38c1d278e6d2",
    "job_name": "ManualSyncAliResourceJob",
    "start_time": 1751049902502,
    "status": "failed"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# ShowJobDetail

Querying Task Details.

- Service: COC (COC)
- API Version: v1
- Request: `GET /v1/jobs/{{job_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --job_id
    required    string    path    Task ID
```

## Examples

```bash
hcloud COC ShowJobDetail --cli-profile=profileName --job_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data.id
    string    task id
  data.status
    string    task status
  data.start_time
    string    start time
  data.end_time
    string    end time
  data.domain_id
    string    domain id
  data.job_name
    string    task name
  data.cost
    integer    Total Task Duration
  data.detail
    string    task Execution Result Details
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "cost": null,
    "detail": null,
    "domain_id": "dc2d76541f754d68a4c8d150262d92c2",
    "end_time": null,
    "id": "47cabdf0-a072-4a8b-b4c4-ddc3b12d145f",
    "job_name": "ManualSyncRmsResourceJob",
    "start_time": 1754294698133,
    "status": "running"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

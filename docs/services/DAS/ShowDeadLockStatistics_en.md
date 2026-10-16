# ShowDeadLockStatistics

Show deadlock statistics

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/dead-lock/get-dead-lock-statistics`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID
  --current_time
    required    integer    query    Current time
  --end_time
    required    integer    query    End timestamp ms
  --start_time
    required    integer    query    Start timestamp ms
```

## Examples

1. Run `hcloud DAS ShowDeadLockStatistics --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ShowDeadLockStatistics --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "current_time": 1,
    "end_time": 1,
    "start_time": 1
  }
}
```

```bash
hcloud DAS ShowDeadLockStatistics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  last_day_count
    integer    Total count of deadlocks/lock blocking in the past day
  last_week_count
    integer    Total count of deadlocks/lock blocking in the past week
  last_two_week_count
    integer    Total count of deadlocks/lock blocking in the past 2 weeks
  last_month_count
    integer    Total count of deadlocks/lock blocking in the past month
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

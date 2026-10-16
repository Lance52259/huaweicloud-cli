# ListFutureExecutions

List of future execution time.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `POST /v1/{{project_id}}/schedule-task/future-executions`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --
    optional    object    body    -
  --date_list
    optional    string    body    If the period is by month, the value ranges from 1 to 31 and L (indicating the last day of the current month). The values are separated by commas (,), for example, 1,2,28,L.
  --day_interval
    optional    integer    body    If the period is by day, the task is executed at an interval of *x* days.
  --expire_time
    optional    string    body    Expiration time.
  --month_list
    optional    string    body    If the period is by month, the value ranges from 1 to 12. Multiple values are separated by commas (,), for example, 1,3,12.
  --scheduled_date
    optional    string    body    If the period is specified, the value is a specified date in yyyy-MM-dd.
  --scheduled_time
    optional    string    body    Specified execution time. The format is HH:mm:ss.
  --scheduled_type
    optional    string    body    Execution period type. The options are as follows:
    - FIXED_TIME: specified time.
    - DAY: by day.
    - WEEK: by week.
    - MONTH: by month.
  --time_zone
    optional    string    body    Time zone.
  --week_list
    optional    string    body    If the period is by week, the value ranges from 1 to 7. Multiple values are separated by commas (,), for example, 1,2,7.
```

## Examples

1. Run `hcloud WorkspaceApp ListFutureExecutions --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp ListFutureExecutions --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "": "value",
    "date_list": "value",
    "day_interval": 1,
    "expire_time": "value",
    "month_list": "value",
    "scheduled_date": "value",
    "scheduled_time": "value",
    "scheduled_type": "value",
    "time_zone": "value",
    "week_list": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud WorkspaceApp ListFutureExecutions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  future_executions.[N]
    array<string>    List of future execution time.
  time_zone
    string    Time zone.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "future_executions": [
    "string"
  ],
  "time_zone": "Asia/Shanghai"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

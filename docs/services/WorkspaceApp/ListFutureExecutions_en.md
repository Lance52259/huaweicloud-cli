# ListFutureExecutions

List of future execution time.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `POST /v1/{{project_id}}/schedule-task/future-executions`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WorkspaceApp ListFutureExecutions --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp ListFutureExecutions --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "": "value",
    "date_list": "1,2,28,L",
    "day_interval": 1,
    "expire_time": "2022-03-07T10:40:43.858Z",
    "month_list": "1,3,12",
    "scheduled_date": "2022-12-23",
    "scheduled_time": "09:00:00",
    "scheduled_type": "FIXED_TIME",
    "time_zone": "Asia/Shanghai",
    "week_list": "1,2,7"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WorkspaceApp ListFutureExecutions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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

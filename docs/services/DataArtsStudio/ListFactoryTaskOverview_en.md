# ListFactoryTaskOverview

This API is used to query the instance statuses of the current day, previous day, the day before the previous day, and last seven days.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v2/{{project_id}}/factory/monitor/task-statistics-overview`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    optional    string    header    workspace id
  --is_own
    optional    string    query    Whether to query the current user's instances. The default value is false, which means to query all user instances. When true, which means to query the current user's instances.
  --query_days
    optional    string    query    The number of days queried, with values ranging from today, yesterday, and before_ Yesterday, all, default to today, indicates querying today's data and supports querying data from the past 7 days.
    today：Query the number of instance statuses for the day,
    yesterday：Query the number of instance statuses from yesterday,
    before_yesterday：Query the number of instance statuses from the day before yesterday,
    all：Query the total number of instance statuses from 7 days ago to the current day.
```

## Examples

```bash
hcloud DataArtsStudio ListFactoryTaskOverview --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  fail_count
    integer    Number of failed instances
  force_success_count
    integer    Number of instances successfully forced
  freeze_count
    integer    Number of frozen instances
  ignore_success_count
    integer    Ignoring the number of failed instances
  manual_stop_count
    integer    Number of cancelled instances
  pause_count
    integer    Number of paused instances
  running_count
    integer    Number of running instances
  running_exception_count
    integer    Number of abnormal instances
  skip_count
    integer    Number of skipped instances
  success_count
    integer    Number of successful instances running
  total_count
    integer    Total number of instances
  waiting_confirm_count
    integer    Number of instances to be confirmed for execution
  waiting_count
    integer    Number of instances waiting to run
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "fail_count": 0,
  "force_success_count": 0,
  "freeze_count": 0,
  "ignore_success_count": 0,
  "manual_stop_count": 6,
  "pause_count": 0,
  "running_count": 0,
  "running_exception_count": 0,
  "skip_count": 0,
  "success_count": 15,
  "total_count": 21,
  "waiting_confirm_count": 0,
  "waiting_count": 0
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLF.20990",
  "error_msg": "Cannot perform the operation because the release package has been released."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

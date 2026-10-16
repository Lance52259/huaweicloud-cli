# ListFactoryAlarmInfo

This API is used to query the alarm notifications in a specified period.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v2/{{project_id}}/factory/alarm-info`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    optional    string    header    workspace ID
  --end_time
    optional    integer    query    The last time of the alarm, default to the current time, with a 13 digit timestamp
  --limit
    optional    integer    query    Paging returns results, specifying the maximum number of records per page. Default value 10
  --offset
    optional    integer    query    The starting page for pagination, with a default value of 0. The value range is greater than or equal to 0.
  --start_time
    optional    integer    query    The start time of the alarm, default to one hour before the current time, with a 13 digit timestamp
```

## Examples

1. Run `hcloud DataArtsStudio ListFactoryAlarmInfo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ListFactoryAlarmInfo --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "end_time": 1,
    "limit": 1,
    "offset": 1,
    "start_time": 1
  }
}
```

```bash
hcloud DataArtsStudio ListFactoryAlarmInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  alarm_info.[N].alarm_time
    integer    Alarm notification time
  alarm_info.[N].job_name
    string    job name
  alarm_info.[N].schedule_type
    integer    Job instance scheduling method, value range is 0 normal scheduling, 2 manual scheduling, 5 data supplementation, 6 sub job scheduling, 7 single scheduling
  alarm_info.[N].send_msg
    string    Sending messages
  alarm_info.[N].plan_time
    integer    plan time
  alarm_info.[N].remind_type
    integer    Alarm notification type, value range is 0 successful operation, 1 abnormal/failed operation, 12 incomplete operation, 13 canceled operation
  alarm_info.[N].send_status
    integer    Sending status, value range, 0 is Sending successful, 1 is Sending failed
  alarm_info.[N].job_id
    integer    job id
  total
    integer    Number of notification records
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "alarm_info": [
    "string"
  ],
  "total": 20
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLF.0810",
  "error_msg": "Task does not exist."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

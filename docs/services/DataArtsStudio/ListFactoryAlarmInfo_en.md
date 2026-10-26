# ListFactoryAlarmInfo

This API is used to query the alarm notifications in a specified period.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v2/{{project_id}}/factory/alarm-info`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio ListFactoryAlarmInfo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ListFactoryAlarmInfo --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio ListFactoryAlarmInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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

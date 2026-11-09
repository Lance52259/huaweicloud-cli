# UpdateDispatches



- Service: ROMA (ROMA)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/fdi/instances/{{instance_id}}/tasks/{{task_id}}/dispatches/{{dispatch_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --dispatch_id
    required    string    path    Schedule ID, the unique identifier of a schedule.
  --instance_id
    required    string    path    Instance ID.
  --task_id
    required    string    path    Task ID, the unique identifier of a task.
  --cron
    optional    string    body    Cron expression for a schedule.
  --dispatch_interval
    optional    integer    body    Interval for executing a schedule.
  --period
    optional    string    body    Unit of the execution period of a schedule. If the Cron expression is used, the value is empty.
     - MIN (minute)
     - HOUR (hour)
     - DAY (day)
     - WEEK (week)
     - MON (month)
  --remark
    optional    string    body    Remarks of a schedule.
  --start_datetime
    optional    integer    body    Time when a schedule starts to be executed.
  --use_quartz_cron
    optional    boolean    body    Whether the schedule uses the Cron expression.
     - true (using the Cron expression)
     - false (not using the Cron expression)
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ROMA UpdateDispatches --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ROMA UpdateDispatches --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "cron": "0 30 12 * * ?",
    "dispatch_interval": 1,
    "period": "MIN",
    "remark": "test",
    "start_datetime": 1605234403206,
    "use_quartz_cron": false
  },
  "path": {
    "dispatch_id": "value",
    "instance_id": "value",
    "project_id": "value",
    "task_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ROMA UpdateDispatches --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  created_date
    integer    Time when a schedule is created.
  cron
    string    Cron expression for a schedule.
  dispatch_id
    string    Schedule ID.
  dispatch_interval
    integer    Interval for executing a schedule.
  last_modified_date
    integer    Last modification time of a schedule.
  period
    string    Unit of the execution period of a schedule. If the Cron expression is used, the value is empty.
     - MIN (minute)
     - HOUR (hour)
     - DAY (day)
     - WEEK (week)
     - MON (month)
  remark
    string    Remarks of a schedule.
  start_datetime
    integer    Time when a schedule starts to be executed.
  task_id
    string    ID of a task associated with a schedule.
  use_quartz_cron
    boolean    Whether the schedule uses the Cron expression.
     - true (using the Cron expression)
     - false (not using the Cron expression)
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "created_date": 1605570764692,
  "dispatch_id": "0b046396c0f84687840c37c642389609",
  "dispatch_interval": 1,
  "last_modified_date": 1605570764692,
  "period": "DAY",
  "remark": "123",
  "start_datetime": 1605597966246,
  "task_id": "34bb58f48c684b5ea1158cff69b9fbe4",
  "use_quartz_cron": false
}
```
### Error response example (HTTP 400)

```json
{
  "code": 400,
  "reason": {
    "error_code": "FDI.3149",
    "error_msg": "The task ID is empty."
  }
}
```
### Error response example (HTTP 404)

```json
{
  "code": 404,
  "reason": {
    "error_code": "FDI.3180",
    "error_msg": "This task is not in the project."
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

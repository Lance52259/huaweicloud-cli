# ListMonitorInfos

This API is used to query the monitoring information about all tasks.

- Service: ROMA (ROMA)
- API Version: v2
- Request: `GET /v2/{{project_id}}/fdi/instances/{{instance_id}}/task-monitors`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --execute_status
    optional    string    query    Execution status of the task to be searched for. This parameter is optional. If it is left empty, the system searches for all tasks.
     - UNSTARTED
     - WAITING
     - RUNNING
     - SUCCESS
     - CANCELLED
     - ERROR
  --limit
    optional    integer    query    Number of items displayed on each page. The maximum value is 999. If the value exceeds 999, only 999 items are returned.
  --offset
    optional    integer    query    Offset of pagination in pagination query. The query starts from this offset. If the offset is less than 0, the value is automatically converted to 0.
  --task_name
    optional    string    query    Name of the task to be searched for. Fuzzy search is supported. This parameter is case sensitive and optional. If this parameter is left empty, the system searches for all tasks.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ROMA ListMonitorInfos --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ROMA ListMonitorInfos --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "execute_status": "value",
    "limit": 1,
    "offset": 1,
    "task_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ROMA ListMonitorInfos --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  entities.[N].cron
    string    Cron expression. This parameter is available only when the scheduled task is used and use_quartz_cron is set to true.
  entities.[N].dispatch_interval
    integer    Scheduling period, which is used together with the period field to determine the scheduling interval. This parameter is available only when the scheduled task is used and use_quartz_cron is set to false.
  entities.[N].enterprise_project_id
    string    ID of the enterprise project to which the task belongs. The default value is 0.
  entities.[N].execute_status
    string    Last execution status of a task.
     - UNSTARTED
     - WAITING
     - RUNNING
     - SUCCESS
     - CANCELLED
     - ERROR
  entities.[N].ext_type
    string    Extended task type. If the current task is a CDC composite task, the value of this field is CDC. Otherwise, the value is null.
  entities.[N].last_execute_time
    integer    Latest time when a task is executed. The value is in the format of timestamp(ms) and uses the UTC time zone.
  entities.[N].period
    string    Unit of the scheduling period, such as day and hour. This parameter is available only for scheduled tasks and when use_quartz_cron is set to false.
     - MIN (minute)
     - HOUR (hour)
     - DAY (day)
     - WEEK (week)
     - MON (month)
  entities.[N].position
    string    Phase to which the latest task is executed.
     - ADAPTER (initialization phase)
     - READER (reader phase)
     - WRITER (writer phase)
  entities.[N].source_app_id
    string    ID of the application to which the source data source of the task belongs.
  entities.[N].source_app_name
    string    Name of the application to which the source data source of the task belongs.
  entities.[N].source_instance_id
    string    ID of the instance to which the source data source of the task belongs.
  entities.[N].status
    integer    Task status:
     - 0 (stopped)
     - 1 (running)
  entities.[N].target_app_id
    string    ID of the application to which the destination data source belongs.
  entities.[N].target_app_name
    string    Name of the application to which the destination data source belongs.
  entities.[N].target_instance_id
    string    ID of the instance to which the destination data source belongs.
  entities.[N].task_id
    string    Task ID.
  entities.[N].task_name
    string    Task name.
  entities.[N].task_tag
    string    Task tag.
  entities.[N].task_type
    string    Task type.
     - REALTIME (real-time)
     - TIMING (scheduled)
  entities.[N].use_quartz_cron
    boolean    Whether a task uses the Quartz expression. This parameter is available only for scheduled tasks.
  size
    integer    Number of monitoring records on the current page.
  total
    integer    Total number.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

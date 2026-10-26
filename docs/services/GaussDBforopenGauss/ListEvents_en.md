# ListEvents

This API is used to query events.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3/{{project_id}}/schedule-events`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**:
    Language.
    **Constraints**:
    N/A
    **Range**:
    - zh-cn
    - en-us
    **Default Value**:
    en-us
  --id
    optional    string    query    **Definition**:
    Event ID.    If this parameter is not transferred, all events are queried.  To query a specific event, log in to the [GaussDB console](https://console-intl.huaweicloud.com/gaussdb/?locale=en-us#/gaussdb/management/list), choose Event Management in the navigation pane on the left, and obtain the event ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --instance_id
    optional    string    query    **Definition**:
    Instance ID, this parameter is the unique identifier for the instance created by the user.
    **Constraints**:
    N/A
    **Range**:
    Can only consist of English letters and numbers, with a length of 36 characters.
    **Default Value**:
    N/A
  --level
    optional    string    query    **Definition**:
    Event severity.
    **Constraints**:
    N/A
    **Range**:
    critical  major  minor  info
    **Default Value**:
    N/A
  --limit
    optional    integer    query    **Definition**:
    Number of records returned by a query.
    **Constraints**:
    N/A
    **Range**:
    1~100
    **Default Value**:
    10
  --offset
    optional    integer    query    **Definition**:
    Index offset. The query starts from the next piece of data indexed by this parameter.
    **Constraints**:
    N/A
    **Range**:
    ≥ 0
    **Default Value**:
    0: The query starts from the first data record.
  --order
    optional    string    query    **Definition**:
    Sorting order.
    **Constraints**:
    N/A
    **Range**:
    desc: descending order  asc: ascending order
    **Default Value**:
    N/A
  --sort_field
    optional    string    query    **Definition**:
    Sorting field.
    **Constraints**:
    N/A
    **Range**:
    execution_time_window: sorting by planned execution time  execute_time: sorting by execution time  latest_execution_time: sorting by latest execution time
    **Default Value**:
    N/A
  --status
    optional    string    query    **Definition**:
    Event status.
    **Constraints**:
    N/A
    **Range**:
    inquiring: The event is to be authorized.  scheduled: The event is to be executed.  executing: The event is being executed.  completed: The event is complete.  failed: The event failed.  canceled: The event has been canceled.
    **Default Value**:
    If this parameter is left blank, all statuses are queried.
  --type
    optional    string    query    **Definition**:
    Event type.
    **Constraints**:
    N/A
    **Range**:
    RESTART_NODE: instance node restart.
    **Default Value**:
    If this parameter is left blank, all types are queried.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss ListEvents --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ListEvents --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "id": "value",
    "instance_id": "value",
    "level": "value",
    "limit": 1,
    "offset": 1,
    "order": "value",
    "sort_field": "value",
    "status": "value",
    "type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforopenGauss ListEvents --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    **Definition**:
    Total number of events.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  inquiring_count
    integer    **Definition**:
    Number of events to be authorized.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  schedule_count
    integer    **Definition**:
    Number of events to be executed.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  executing_count
    integer    **Definition**:
    Number of events being executed.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  failed_count
    integer    **Definition**:
    Number of events that failed to be executed.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  events.[N].id
    string    **Definition**:
    Event ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  events.[N].instance_id
    string    **Definition**:
    Instance ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  events.[N].instance_name
    string    **Definition**:
    Instance name.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  events.[N].db_type
    string    **Definition**:
    Database type.
    **Constraints**:
    N/A
    **Range**:
    gaussdbv5: GaussDB database.
    **Default Value**:
    N/A
  events.[N].created_time
    string    **Definition**:
    Event creation time.
    **Constraints**:
    N/A
    **Range**:
    The value is in the yyyy-mm-ddThh:mm:ssZ format.  T is the separator between the calendar and the hourly notation of time. Z indicates the time zone offset. For example, in the Beijing time zone, the offset is +0800.
    **Default Value**:
    N/A
  events.[N].update_time
    string    **Definition**:
    Event update time.
    **Constraints**:
    N/A
    **Range**:
    The value is in the yyyy-mm-ddThh:mm:ssZ format.  T is the separator between the calendar and the hourly notation of time. Z indicates the time zone offset. For example, in the Beijing time zone, the offset is +0800.
    **Default Value**:
    N/A
  events.[N].type
    string    **Definition**:
    Event type.
    **Constraints**:
    N/A
    **Range**:
    RESTART_NODE: instance node restart.
    **Default Value**:
    N/A
  events.[N].impact
    string    **Definition**:
    Impact of the event on the system.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  events.[N].status
    string    **Definition**:
    Event status.
    **Constraints**:
    N/A
    **Range**:
    inquiring: The event is to be authorized.  scheduled: The event is to be executed.  executing: The event is being executed.  completed: The event is complete.  failed: The event failed.  canceled: The event has been canceled.
    **Default Value**:
    N/A
  events.[N].reason
    string    **Definition**:
    Cause of the event.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  events.[N].execution_time_window.planned_execution_time
    string    **Definition**:
    Planned execution time. The format is yyyy-mm-ddThh:mm:ssZ.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  events.[N].execution_time_window.start_time
    string    **Definition**:
    Start time of the time window.
    **Constraints**:
    N/A
    **Range**:
    The value is a UTC time in the format of HH:mm.
    **Default Value**:
    N/A
  events.[N].execution_time_window.end_time
    string    **Definition**:
    End time of the time window.
    **Constraints**:
    N/A
    **Range**:
    The value is a UTC time in the format of HH:mm.
    **Default Value**:
    N/A
  events.[N].level
    string    **Definition**:
    Event severity.
    **Constraints**:
    N/A
    **Range**:
    critical  major  minor  info
    **Default Value**:
    N/A
  events.[N].execute_time
    string    **Definition**:
    Event execution time.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  events.[N].latest_execution_time
    string    **Definition**:
    Time when the event was last executed.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "events": [
    {
      "created_time": "2024-06-30T09:04:35+0800",
      "db_type": "postgresql",
      "execute_time": "",
      "execution_time_window": {
        "end_time": "2024-06-30T24:00:00+0800",
        "planned_execution_time": "2024-06-30T23:00:00+0800",
        "start_time": "2024-06-30T22:00:00+0800"
      },
      "id": "created_time",
      "impact": "Instance Intermittent Disconnection",
      "instance_name": "TestInstance",
      "latest_execution_time": "",
      "level": "MAJOR",
      "reason": "ECS_RESTART",
      "status": "INQUIRING",
      "type": "RESTAT_NODE",
      "update_time": "2024-06-30T09:04:35+0800"
    }
  ],
  "executing_count": 0,
  "failed_count": 0,
  "inquiring_count": 1,
  "schedule_count": 0,
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

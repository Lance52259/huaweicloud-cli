# ShowInstanceScheduleEvents

This API is used to obtain the event list.

- Service: GaussDB (GaussDB)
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
    optional    string    header    **Definition**
    
    Request language type.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    - **en-us**: English
    - **zh-cn**: Chinese
    
    **Default Value**
    
    en-us
  --id
    optional    string    query    **Definition**
    
    Event ID.
    
    You can log in to the management console and view the event ID in the event management list.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    The value contains 36 characters, starting with a UUID and ending with **ev07**. Only letters and digits are allowed.
    
    **Default Value**
    
    N/A
  --instance_id
    optional    string    query    **Definition**
    
    Instance ID, which uniquely identifies an instance.
    
    To obtain this value, see [Querying DB Instances](https://support.huaweicloud.com/intl/en-us/api-taurusdb/ListGaussMySqlInstancesUnifyStatus.html).
    
    **Constraints**
    
    N/A
    
    **Range**
    
    The value contains 36 characters with a suffix of **in07**. Only letters and digits are allowed.
    
    **Default Value**
    
    N/A
  --level
    optional    string    query    **Definition**
    
    Event severity.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    - critical
    - major
    - minor
    - info
    
    **Default Value**
    
    N/A
  --limit
    optional    integer    query    **Definition**
    
    Number of records returned by a query.
    
    **Constraints**
    
    The value must be a non-negative integer.
    
    **Range**
    
    1–100
    
    **Default Value**
    
    10
  --offset
    optional    integer    query    **Definition**
    
    Index offset. The query starts from the next piece of data indexed by this parameter.
    
    **Constraints**
    
    The value must be a non-negative integer.
    
    **Range**
    
    ≥0
    
    **Default Value**
    
    0
  --order
    optional    string    query    **Definition**
    
    Sorting order of the response list (ascending/descending). The value is based on **sort_field**.
    
    **Constraints**
    
    This parameter is valid when **sort_field** is not left blank.
    
    **Range**
    
    - **asc**: ascending order
    - **desc**: descending order
    
    **Default Value**
    
    N/A
  --sort_field
    optional    string    query    **Definition**
    
    Sorting field of the response list.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    - **created_time**: sorting by creation time
    - **updated_time**: sorting by update time
    - **execution_time_window**: sorting by execution time window
    - **execute_time**: sorting by execution time
    
    **Default Value**
    
    N/A
  --status
    optional    string    query    **Definition**
    
    Event status.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    - **inquiring**: The event is to be authorized.
    - **scheduled**: The event is to be executed.
    - **executing**: The event is being executed.
    - **completed**: The execution is completed.
    - **canceled**: The event is closed.
    - **failed**: The event failed to be executed.
    
    **Default Value**
    
    N/A
  --type
    optional    string    query    **Definition**
    
    Event type.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    - **system.lifecycle.rebuild_node**: read replica rebuilding event
    - **system.lifecycle.db_upgrade**: minor version upgrade event of the database kernel
    - **system.scheduled_event.high_cpu_memory**: high CPU or memory load event of an instance. The instance specifications need to be changed.
    
    **Default Value**
    
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB ShowInstanceScheduleEvents --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB ShowInstanceScheduleEvents --skeleton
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
hcloud GaussDB ShowInstanceScheduleEvents --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    **Definition**
    
    Total number of events.
    
    **Range**
    
    N/A
  inquiring_count
    integer    **Definition**
    
    Number of events to be authorized.
    
    **Range**
    
    N/A
  schedule_count
    integer    **Definition**
    
    Number of events to be executed.
    
    **Range**
    
    N/A
  executing_count
    integer    **Definition**
    
    Number of events being executed.
    
    **Range**
    
    N/A
  failed_count
    integer    **Definition**
    
    Number of events that failed to be executed.
    
    **Range**
    
    N/A
  events.[N].id
    string    **Definition**
    
    Event ID.
    
    **Range**
    
    The value contains 36 characters, starting with a UUID and ending with **ev07**. Only letters and digits are allowed.
  events.[N].category
    string    **Definition**
    
    Event category.
    
    **Range**
    
    **Maintenance**: planned O&M event
  events.[N].impact
    string    **Definition**
    
    Event impact.
    
    **Range**
    
    N/A
  events.[N].status
    string    **Definition**
    
    Event status.
    
    **Range**
    
      - **inquiring**: The event is to be authorized.
      - **scheduled**: The event is to be executed.
      - **executing**: The event is being executed.
    - **completed**: The execution is completed.
      - **canceled**: The event is closed.
      - **failed**: The event failed to be executed.
  events.[N].reason
    string    **Definition**
    
    Event cause.
    
    **Range**
    
    N/A
  events.[N].level
    string    **Definition**
    
    Event severity.
    
    **Range**
    
    - critical
    - major
    - minor
    - info
  events.[N].instance_id
    string    **Definition**
    
    Instance ID.
    
    **Range**
    
    The value contains 36 characters, starting with a UUID and ending with **in07**. Only letters and digits are allowed.
  events.[N].instance_name
    string    **Definition**
    
    Instance name.
    
    **Range**
    
    The name must start with a letter and consist of 4 to 64 characters. Only letters (case-sensitive), digits, hyphens (-), and underscores (_) are allowed.
  events.[N].db_type
    string    **Definition**
    
    Engine name.
    
    **Range**
    
    **taurus**: TaurusDB Enterprise Edition
  events.[N].created_time
    string    **Definition**
    
    Creation time. UTC time. The format is yyyy-mm-ddThh:mm:ssZ.
    **T** is the separator between the calendar and the hourly notation of time. **Z** indicates the time zone offset. For example, if the time zone offset is one hour, "+0100" is displayed.
    
    **Range**
    
    N/A
  events.[N].updated_time
    string    **Definition**
    
    Update time. UTC time. The format is yyyy-mm-ddThh:mm:ssZ.
    **T** is the separator between the calendar and the hourly notation of time. **Z** indicates the time zone offset. For example, if the time zone offset is one hour, "+0100" is displayed.
    
    **Range**
    
    N/A
  events.[N].type
    string    **Definition**
    
    Event type.
    
    **Range**
    
    - **system.lifecycle.rebuild_node**: read replica rebuilding event
    - **system.lifecycle.db_upgrade**: minor version upgrade event of the database kernel
    - **system.scheduled_event.high_cpu_memory**: high CPU or memory load event of an instance. The instance specifications need to be changed.
  events.[N].extend_info
    string    **Definition**
    
    Extended information.
    
    **Range**
    
    N/A
  events.[N].execute_time
    string    **Definition**
    
    Event execution time. UTC time. The format is yyyy-mm-ddThh:mm:ssZ.
    **T** is the separator between the calendar and the hourly notation of time. **Z** indicates the time zone offset. For example, if the time zone offset is one hour, "+0100" is displayed.
    
    **Range**
    
    N/A
  events.[N].execution_time_window.planned_execution_day
    string    **Definition**
    
    Planned execution date, in the format of yyyy-MM-dd.
    
    **Range**
    
    N/A
  events.[N].execution_time_window.start_time
    string    **Definition**
    
    Start time of the event execution window, in the format of hh:mm.
    
    **Range**
    
    N/A
  events.[N].execution_time_window.end_time
    string    **Definition**
    
    End time of the event execution window, in the format of hh:mm.
    
    **Range**
    
    N/A
  events.[N].event_entities.[N].event_entity_id
    string    **Definition**
    
    Event object ID.
    
    **Range**
    
    Instance ID or node ID. The value contains 36 characters with a suffix of **in07** or **no07**. Only letters and digits are allowed.
  events.[N].event_entities.[N].event_entity_status
    string    **Definition**
    
    Execution status of an event object.
    
    **Range**
    
      - **inquiring**: The event is to be authorized.
      - **scheduled**: The event is to be executed.
      - **executing**: The event is being executed.
    - **completed**: The execution is completed.
      - **canceled**: The event is closed.
      - **failed**: The event failed to be executed.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "events": [
    {
      "category": "Maintenance",
      "created_time": "2025-12-15T13:00:00Z",
      "db_type": "taurus,",
      "event_entities": [
        {
          "event_entity_id": "9b8c6f2c77d04327b131bc704e9cfc02no07",
          "event_entity_status": "scheduled"
        },
        {
          "event_entity_id": "9b8c6f2c77d04327b131bc704e9cfc02no07",
          "event_entity_status": "scheduled"
        }
      ],
      "execute_time\"": "2025-12-16T13:00:56Z",
      "execution_time_window": {
        "end_time": "02:00",
        "planned_execution_day": "2025-12-30T00:05:00Z",
        "start_time": "01:00"
      },
      "id": "6d33540dff4b428abccf00114e071fbcev07",
      "impact": "The instance is temporarily interrupted during the rebuild.",
      "instance_id": "4d9386406bdd481da555e7c16b8e0599in07",
      "instance_name": "Taurusdb-2c7a",
      "level": "major",
      "reason": "The virtual machine has a container escape security risk. The TaurusDB instance needs to rebuild node.",
      "status": "completed",
      "type": "system.lifecycle.rebuild_node",
      "updated_time": "2025-12-16T13:08:25Z"
    }
  ],
  "executing_count": 0,
  "failed_count": 0,
  "inquering_count": 0,
  "schedule_count": 0,
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

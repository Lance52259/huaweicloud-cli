# ListScheduledEvents

- query the list of scheduled events
- support viewing scheduled events from the past 7 days

- Service: ECS (ECS)
- API Version: v2
- Request: `GET /v3/{{project_id}}/instance-scheduled-events`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --id
    optional    string    query    Event id
  --instance_id
    optional    array<string>    query    Instance ID
  --limit
    optional    integer    query    Number of events displayed per page
  --marker
    optional    string    query    start querying from the next data entry after the event specified by marker。
  --publish_since
    optional    string    query    Event publication start time
  --publish_until
    optional    string    query    Event publication end time
  --state
    optional    array<string>    query    Event state
  --type
    optional    array<string>    query    Event type
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ECS ListScheduledEvents --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ECS ListScheduledEvents --skeleton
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
    "instance_id": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "publish_since": "value",
    "publish_until": "value",
    "state": [
      "value1"
    ],
    "type": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ECS ListScheduledEvents --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  events.[N].id
    string    Event ID
  events.[N].type
    string    Event type
  events.[N].state
    string    Event state
  events.[N].publish_time
    string    Event publication time
  events.[N].start_time
    string    Event start time
  events.[N].finish_time
    string    Event completion time
  events.[N].not_before
    string    Planned start time of event execution
  events.[N].not_after
    string    Planned completion time of event execution
  events.[N].not_before_deadline
    string    Deadline for the planned start time of event execution
  events.[N].description
    string    Event Description
  events.[N].instance_id
    string    Instance ID
  events.[N].execute_options.device
    string    Local disk device name
  events.[N].execute_options.wwn
    string    Unique identifier for local disk mount
  events.[N].execute_options.serial_number
    string    Local disk serial number
  events.[N].execute_options.resize_target_flavor_id
    string    flavor ID
  events.[N].execute_options.migrate_policy
    string    Instance migration strategy
  events.[N].execute_options.executor
    string    executor
  events.[N].source.type
    string    Scheduled Event Source Type
  events.[N].source.host_scheduled_event_id
    string    Host Scheduled Event ID
  page_info.next_marker
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "events": [
    {
      "description": "string",
      "execute_options": {
        "device": "string",
        "executor": "string",
        "migrate_policy": "string",
        "resize_target_flavor_id": "string",
        "serial_number": "string",
        "wwn": "string"
      },
      "finish_time": "string",
      "id": "string",
      "instance_id": "string",
      "not_after": "string",
      "not_before": "string",
      "not_before_deadline": "string",
      "publish_time": "string",
      "source": {
        "host_scheduled_event_id": "string",
        "type": "string"
      },
      "start_time": "string",
      "state": "string",
      "type": "string"
    }
  ],
  "page_info": {
    "next_marker": "string"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# ListActiveOrHistoryAlarms

This interface is used to query the alarm list.

- Service: LTS (LTS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/{{domain_id}}/lts/alarms/sql-alarm/query`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --domain_id
    required    string    path    domainId
  --type
    required    string    query    Indicates whether an active alarm or a historical alarm is generated.
  --limit
    optional    integer    query    Data volume per page
  --marker
    optional    string    query    The value is the ID of the last record on the previous page. (Enter the value of previous_marker or next_marker returned on the previous page.)
  --whether_custom_field
    required    boolean    body    Indicates whether to customize the query time segment.
  --alarm_level_ids.[N]
    optional    array<string>    body    alarm severity("Critical","Major","Minor","Info")
  --end_time
    optional    integer    body    End time of a user-defined time segment (timestamp)
  --search
    optional    string    body    Keyword search criteria
  --sort.order
    optional    string    body    sort
  --sort.order_by.[N]
    optional    array<string>    body    Sorting field
  --start_time
    optional    integer    body    Start time of a customized time segment (timestamp)
  --step
    optional    integer    body    Keyword search criteria
  --time_range
    optional    string    body    Non-customized time range (unit: minute)
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud LTS ListActiveOrHistoryAlarms --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud LTS ListActiveOrHistoryAlarms --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "alarm_level_ids": [
      {}
    ],
    "end_time": 1628327321403,
    "search": "value",
    "sort": {
      "order": "value",
      "order_by": [
        {}
      ]
    },
    "start_time": 1628327321403,
    "step": 1,
    "time_range": "value",
    "whether_custom_field": true
  },
  "path": {
    "domain_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value",
    "type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud LTS ListActiveOrHistoryAlarms --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  events
    array    Alarm information
  events.annotations
    object    Alarm Details
  events.annotations.alarm_action_rule_name
    string    -
  events.annotations.alarm_rule_alias
    string    -
  events.annotations.alarm_rule_url
    string    -
  events.annotations.alarm_status
    string    -
  events.annotations.condition_expression
    string    -
  events.annotations.condition_expression_with_value
    string    -
  events.annotations.current_value
    string    present value
  events.annotations.frequency
    string    -
  events.annotations.log_info
    string    Indicates the ID and name of a log group or stream.
  events.annotations.message
    string    Alarm List Details
  events.annotations.notification_frequency
    string    -
  events.annotations.old_annotations
    string    (SQL/Keyword) Raw data of alarm details
  events.annotations.record_id
    string    -
  events.annotations.recovery_policy
    boolean    -
  events.annotations.results
    array    -
  events.annotations.results.eps_id
    string    -
  events.annotations.results.log_group_name
    string    -
  events.annotations.results.log_group_name_alias
    string    -
  events.annotations.results.log_stream_name
    string    -
  events.annotations.results.log_stream_name_alias
    string    -
  events.annotations.results.time
    string    -
  events.annotations.type
    string    -
  events.arrives_at
    integer    Time of arrival (timestamp)
  events.ends_at
    integer    Alarm Clearance Time (Timestamp)
  events.id
    string    alarm ID
  events.metadata
    object    Alarm information
  events.metadata.event_id
    string    alarm ID
  events.metadata.event_name
    string    alarm name
  events.metadata.event_severity
    string    alarm severity
  events.metadata.event_subtype
    string    -
  events.metadata.event_type
    string    alarm type
  events.metadata.log_group_name
    string    Log Group Original Name
  events.metadata.log_stream_name
    string    Log Stream Original Name
  events.metadata.lts_alarm_type
    string    Alarm rule type (SQL/Keyword)
  events.metadata.resource_id
    string    Log Group/Stream Name
  events.metadata.resource_provider
    string    alarm source
  events.metadata.resource_type
    string    resource type
  events.starts_at
    integer    Alarm generation time (time stamp)
  events.timeout
    integer    Time when an alarm is automatically cleared (timestamp)
  events.type
    string    Alarm rule type (SQL/Keyword)
  page_info
    object    Paging Details
  page_info.current_count
    string    Number of entries returned on this page
  page_info.next_marker
    string    Return to the query address on the next page. If this parameter is left blank, there is no data.
  page_info.previous_marker
    string    Return to the previous page to query the address.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "events": [
    {
      "annotations": {
        "alarm_action_rule_name": "string",
        "alarm_rule_alias": "string",
        "alarm_rule_url": "string",
        "alarm_status": "string",
        "condition_expression": "string",
        "condition_expression_with_value": "string",
        "current_value": "string",
        "frequency": "string",
        "log_info": "string",
        "message": "string",
        "notification_frequency": "string",
        "old_annotations": "string",
        "record_id": "string",
        "recovery_policy": true,
        "results": [
          {
            "eps_id": "string",
            "log_group_name": "string",
            "log_group_name_alias": "string",
            "log_stream_name": "string",
            "log_stream_name_alias": "string",
            "time": "string"
          }
        ],
        "type": "string"
      },
      "arrives_at": 1628327321403,
      "ends_at": 1628327321403,
      "id": "string",
      "metadata": {
        "event_id": "string",
        "event_name": "string",
        "event_severity": "string",
        "event_subtype": "string",
        "event_type": "string",
        "log_group_name": "string",
        "log_stream_name": "string",
        "lts_alarm_type": "string",
        "resource_id": "string",
        "resource_provider": "string",
        "resource_type": "string"
      },
      "starts_at": 1628327321403,
      "timeout": 1628327321403,
      "type": "string"
    }
  ],
  "page_info": {
    "current_count": "string",
    "next_marker": "string",
    "previous_marker": "string"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

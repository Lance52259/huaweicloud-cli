# ListEvents

This API is used to query events and alarms of a user.

- Service: AOM (AOM)
- API Version: v2
- Request: `POST /v2/{{project_id}}/events`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Enterprise-Project-Id
    optional    string    header    Enterprise project ID.
    - To query instances in an enterprise project, enter the enterprise project ID.
    - To query instances in all enterprise projects, enter **all_granted_eps**.
  --limit
    optional    integer    query    Maximum number of records returned for each query. Default: 1,000.
  --marker
    optional    string    query    Pagination marker. The initial value is **0**, and the subsequent value is the value of **next_marker** in the response body.
  --type
    optional    string    query    Type of information to be queried.
    - active_alert: Active alarms are to be queried.
    - history_alert: Historical alarms are to be queried.
    If this parameter is not transferred or other values are transferred, information that meets the specified search criteria will be returned.
  --time_range
    required    string    body    Time range specified to query data of the last N minutes when the client time is inconsistent with the server time. It can also be used to accurately query the data of a specified period.
    
    Example:
    
    - -1.-1.60: indicates that the data of the latest 60 minutes is queried. This query is based on the server time regardless of the current client time.
    - 1650852000000.1650852300000.5: indicates the five minutes from 10:00:00 to 10:05:00 on April 25, 2022 GMT+08:00.
    
    Format:
    
    startTimeInMillis.endTimeInMillis.durationInMinutes
    
    Parameter description:
    
    - startTimeInMillis: start time (UTC) of the query, in milliseconds. If this parameter is set to **-1**, the server calculates the start time as follows: endTimeInMillis – durationInMinutes × 60 × 1000. For example, -1.1650852300000.5 is equivalent to 1650852000000.1650852300000.5.
    - endTimeInMillis: end time (UTC) of the query, in milliseconds. If this parameter is set to **-1**, the server calculates the end time as follows: startTimeInMillis + durationInMinutes × 60 × 1000. If the calculated end time is later than the current system time, the current system time is used. For example, 1650852000000.-1.5 is equivalent to 1650852000000.1650852300000.5.
    - durationInMinutes: query time span, in minutes. The value must be greater than 0 and greater than or equal to the result of (endTimeInMillis – startTimeInMillis)/(60 ×1000) – 1. If both the start time and end time are set to **-1**, the system sets the end time to the current UTC time (in milliseconds) and calculates the start time as follows: endTimeInMillis – durationInMinutes × 60 × 1000. For example, **-1.-1.60** indicates the latest 60 minutes.
    
    Constraint: 
    
    In a single request, the following condition must be met: durationInMinutes × 60/period ≤ 1,440
  --metadata_relation.[N].key
    optional    string    body    Key specified for query, which corresponds to the key in the metadata. This parameter is mandatory if **metadata_relation** is not empty.
  --metadata_relation.[N].relation
    optional    string    body    Relationship between search criteria.
    - AND: All criteria must be met.
    - OR: One of the criteria needs to be met.
    - NOT: None of the criteria can be met.
  --metadata_relation.[N].value.[N]
    optional    array<string>    body    Value of the specified key in the search criterion.
  --search
    optional    string    body    Field specified for fuzzy query, which can be left blank. If this field is not left blank, fuzzy query can be performed accordingly. In that case, the metadata field is mandatory.
  --sort.order
    optional    string    body    Sorting order. asc: ascending order. desc: descending order.
  --sort.order_by.[N]
    optional    array<string>    body    List of sorted fields. Fields in this list are sorted based on the specified order. This parameter is mandatory if **sort** is not empty.
  --step
    optional    integer    body    Statistical step (unit: ms). For example, if the statistical step is one minute, set this parameter to 60,000.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AOM ListEvents/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AOM ListEvents/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "metadata_relation": [
      {
        "key": "value",
        "relation": "value",
        "value": [
          {}
        ]
      }
    ],
    "search": "value",
    "sort": {
      "order": "value",
      "order_by": [
        {}
      ]
    },
    "step": 1,
    "time_range": "value"
  },
  "path": {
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
hcloud AOM ListEvents/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  events.[N].starts_at
    integer    Time when an event or alarm is generated (CST timestamp precise down to the millisecond).
  events.[N].ends_at
    integer    Time when an event or alarm is cleared (CST timestamp precise down to the millisecond). 0: The event or alarm is not deleted.
  events.[N].timeout
    integer    Duration (in milliseconds) at which an alarm is automatically cleared. For example, if an alarm needs to be automatically cleared in one minute, set this parameter to 60000. The default value is 3 days (that is, 3 days x 24 hours x 60 minutes x 1000 ms = 4,320,000 ms).
  events.[N].metadata.{*}
    string    Details of an event or alarm. The value is a key-value pair. The following fields are mandatory:
    
    - **event_name**: event or alarm name, which is a string.
    
    - **event_severity**: event severity, which is an enumerated value with string elements. Options: **Critical**, **Major**, **Minor**, and **Info**.
    
    - **event_type**: event type, which is an enumerated value with string elements. Options: **event** and **alarm**.
    
    - **resource_provider**: name of a cloud service corresponding to an event, which is a string.
    
    - **resource_type**: type of the resource corresponding to an event, which is a string.
    
    - **resource_id**: resource ID corresponding to an event, which is a string.
  events.[N].annotations.{*}
    object    Additional field for an event or alarm, which can be left blank.
  events.[N].attach_rule.{*}
    object    Reserved field for an event or alarm, which can be left blank.
  events.[N].id
    string    Event or alarm ID, which is automatically generated by the system.
  events.[N].event_sn
    string    Alarm serial number.
  events.[N].arrives_at
    integer    Time when an event or alarm is arrived (CST timestamp precise down to the millisecond).
  events.[N].enterprise_project_id
    string    Enterprise project that the Prometheus instance belongs to.
  events.[N].policy.{*}
    object    Notification rule name.
  page_info.current_count
    integer    Total number of events or alarms on the current page
  page_info.previous_marker
    string    Previous marker
  page_info.next_marker
    string    Next marker
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "events": [
    {
      "annotations": {
        "alarm_fix_suggestion_zh_cn": "Suggestions",
        "alarm_probableCause_zh_cn": "Possible Causes",
        "message": "Alarm Details"
      },
      "arrives_at": 16377362908000,
      "ends_at": 0,
      "enterprise_project_id": "0",
      "event_sn": "1283514476372426755",
      "id": "6775161208461480000",
      "metadata": {
        "event_name": "test",
        "event_severity": "Major",
        "event_type": "alarm",
        "resource_id": "ecs123",
        "resource_provider": "ecs",
        "resource_type": "vm"
      },
      "policy": {},
      "starts_at": 16377362908000,
      "timeout": 60000
    }
  ],
  "page_info": {
    "current_count": 1,
    "next_marker": "",
    "previous_marker": "0"
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "AOM.08032002",
  "error_message": "The request body is illegal",
  "error_type": "SC_BAD_REQUEST"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "AOM.0403",
  "error_message": "auth failed.",
  "error_type": "AUTH_FAILED",
  "trace_id": null
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "AOM.0403",
  "error_message": "auth failed.",
  "error_type": "AUTH_FAILED",
  "trace_id": null
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "APM.00000500",
  "error_message": "Internal Server Error",
  "trace_id": null
}
```
### Error response example (HTTP 503)

```json
{
  "error_code": "AOM.0503",
  "error_message": "SC_NOT_IMPLEMENTED",
  "error_type": "SC_NOT_IMPLEMENTED"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# CountEvents

This API is used to count events and alarms that meet specified conditions.

- Service: AOM (AOM)
- API Version: v2
- Request: `POST /v2/{{project_id}}/events/statistic`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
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
    optional    string    body    Field specified for fuzzy query, which can be left blank. If this field is not left blank, the system will return metadata's mandatory fields that are fuzzily matched.
  --sort.order
    optional    string    body    Sorting order. asc: ascending order. desc: descending order.
  --sort.order_by.[N]
    optional    array<string>    body    List of sorted fields. Fields in this list are sorted based on the specified order.
  --step
    optional    integer    body    Statistical step. Unit: ms. For example, if an alarm is cleared after 1 minute, set this parameter to **60000**. Min.: 1 minute.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AOM CountEvents/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AOM CountEvents/v2 --skeleton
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
    "type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AOM CountEvents/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  step
    integer    Statistical step (unit: ms). For example, if the statistical step is one minute, set this parameter to 60,000.
  timestamps.[N]
    array<integer>    Time series object corresponding to the statistical result.
  series.[N].event_severity
    string    Enumerated values of event or alarm severities.
  series.[N].values.[N]
    array<integer>    Event or alarm statistical result.
  summary.{*}
    integer    Alarm statistics summary.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "series": [
    {
      "event_severity": "Critical",
      "values": [
        2,
        3,
        3,
        1,
        0
      ]
    },
    {
      "event_severity": "Major",
      "values": [
        4,
        3,
        5,
        4,
        0
      ]
    },
    {
      "event_severity": "Minor",
      "values": [
        3,
        1,
        1,
        1,
        0
      ]
    },
    {
      "event_severity": "Info",
      "values": [
        0,
        0,
        0,
        0,
        0
      ]
    }
  ],
  "step": 60000,
  "summary": {
    "critical_count": 9,
    "info_count": 0,
    "major_count": 16,
    "minor_count": 6
  },
  "timestamps": [
    1711788600000,
    1711788660000,
    1711788720000,
    1711788780000,
    1711788840000
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "AOM.08033002",
  "error_message": "The request body is illegal",
  "trace_id": ""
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
  "trace_id": ""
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

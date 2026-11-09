# ListWarRooms

Query list of WarRoom information.

- Service: COC (COC)
- API Version: v1
- Request: `POST /v1/external/warrooms/list`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --admin.[N]
    optional    array<string>    body    WarRoom administrator
  --current_users.[N]
    optional    array<string>    body    User id
  --enterprise_project_ids.[N]
    optional    array<string>    body    Enterprise project ID
  --impacted_application_ids.[N]
    optional    array<string>    body    Id list of impacted application
  --incident_levels.[N]
    optional    array<string>    body    Incident Level, multi selection
  --incident_num
    optional    string    body    Incident number is accurately queried
  --limit
    optional    integer    body    limit
  --notification_level.[N]
    optional    array<string>    body    Notification level
  --occur_end_time
    optional    integer    body    The end time of the occurrence
  --occur_start_time
    optional    integer    body    The start time of the occurrence
  --offset
    optional    integer    body    Query the quantity
    The minimum value is 0
    The maximum value is 1000
  --recover_end_time
    optional    integer    body    The recovery end time
  --recover_start_time
    optional    integer    body    The recovery start time
  --region_code_list.[N]
    optional    array<string>    body    Region, multiple selection
  --statistic_flag
    optional    boolean    body    -| Whether it is counted or not, false returns basic information; The true operation returns only the following statistical results total_num, running_num, and closed_num
  --status.[N]
    optional    array<string>    body    WarRoom status
  --title
    optional    string    body    WarRoom name, fuzzy query
  --triggered_end_time
    optional    integer    body    The pull-up end time of WarRoom, default is current time
  --triggered_start_time
    optional    integer    body    The pull-up start time of WarRoom, default is 30 days ago
  --war_room_num
    optional    string    body    WarRoom number, for front-end
  --war_room_nums.[N]
    optional    array<string>    body    WarRoom number, when this filter is present, other filter conditions are ignored
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud COC ListWarRooms --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC ListWarRooms --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "admin": [
      {}
    ],
    "current_users": [
      {}
    ],
    "enterprise_project_ids": [
      {}
    ],
    "impacted_application_ids": [
      {}
    ],
    "incident_levels": [
      {}
    ],
    "incident_num": "string",
    "limit": 0,
    "notification_level": [
      {}
    ],
    "occur_end_time": 0,
    "occur_start_time": 0,
    "offset": 0,
    "recover_end_time": 0,
    "recover_start_time": 0,
    "region_code_list": [
      {}
    ],
    "statistic_flag": true,
    "status": [
      {}
    ],
    "title": "string",
    "triggered_end_time": 0,
    "triggered_start_time": 0,
    "war_room_num": "string",
    "war_room_nums": [
      {}
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud COC ListWarRooms --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  provider_code
    string    Provider code
  error_code
    string    The response code, range 0000~9999, the value is 0 in normal cases
  error_msg
    string    Description of the response
  data.list.[N].id
    string    Primary key
  data.list.[N].title
    string    Title
  data.list.[N].admin
    string    WarRoom Administrator
  data.list.[N].recover_member.[N]
    array<string>    Recovery members
  data.list.[N].recover_leader.[N]
    array<string>    Master Recovery Responsible
  data.list.[N].incident.id
    string    Primary key
  data.list.[N].incident.incident_id
    string    Incident id
  data.list.[N].incident.alarm_id
    string    Alarm Ticket Id
  data.list.[N].incident.is_change_event
    boolean    Is this incident a change event
  data.list.[N].incident.source_id
    integer    source id
  data.list.[N].incident.failure_level
    string    Failure level
  data.list.[N].incident.incident_url
    string    Incident url
  data.list.[N].source
    string    The source of the incident
  data.list.[N].regions.[N].code
    string    Primary key
  data.list.[N].regions.[N].name
    string    Name
  data.list.[N].change_num
    string    Change number
  data.list.[N].occur_time
    integer    Start time
  data.list.[N].recover_time
    integer    Recovery time
  data.list.[N].fault_cause
    string    Cause of the failure
  data.list.[N].create_time
    integer    Create time
  data.list.[N].first_report_time
    integer    Time of first notification
  data.list.[N].recovery_notification_time
    integer    Recovery of notification time
  data.list.[N].fault_impact
    string    Failure Impact
  data.list.[N].description
    string    WarRoom description
  data.list.[N].circular_level
    string    Notification level The tenant area is the same as the incident level
  data.list.[N].war_room_status.id
    string    Enumeration value id
  data.list.[N].war_room_status.name_zh
    string    The Chinese name of the enumeration value
  data.list.[N].war_room_status.name_en
    string    The English name of the enumeration value
  data.list.[N].war_room_status.type
    string    Enumeration type
  data.list.[N].impacted_application.[N].id
    string    Primary key
  data.list.[N].impacted_application.[N].name
    string    Name
  data.list.[N].processing_duration
    integer    Processing Duration (minutes)
  data.list.[N].restoration_duration
    integer    Recovery Duration (minutes)
  data.list.[N].war_room_num
    string    WarRoom number
  data.list.[N].enterprise_project_id
    string    Enterprise project id
  data.total
    integer    Total
  data.running_num
    integer    Total number of WarRooms in progress
  data.closed_num
    integer    Total number of closed WarRooms
  data.total_num
    integer    Total number of WarRooms
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": "string"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "provider_code": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

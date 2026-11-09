# CreateSqlAlarmRule

This interface is used to create SQL alarms. Currently, each account can create a maximum of 200 keyword alarms and SQL alarms.

- Service: LTS (LTS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/lts/alarms/sql-alarm-rule`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --domain_id
    required    string    body    domainId
  --frequency.type
    required    string    body    Time type.
  --notification_frequency
    required    integer    body    Notification frequency, in minutes.
  --sql_alarm_rule_name
    required    string    body    SQL Alarm Name
  --sql_requests.[N].log_group_id
    required    string    body    Log group ID
  --sql_requests.[N].log_stream_id
    required    string    body    Log stream ID
  --sql_requests.[N].sql
    required    string    body    SQL statement
  --alarm_action_rule_name
    optional    string    body    Alarm Action Rule Name
    >Either alarm_action_rule_name or notification_save_rule can be set. If both alarm_action_rule_name and notification_save_rule are set, alarm_action_rule_name is preferred.
  --condition_expression
    optional    string    body    Condition expression
  --condition_expressions.[N].alarm_level
    optional    string    body    -
  --condition_expressions.[N].condition_expression
    optional    string    body    -
  --enterprise_project_id
    optional    string    body    -
  --frequency.cron_expr
    optional    string    body    This field is used when type is set to CRON.
  --frequency.day_of_week
    optional    integer    body    This field is used when the field type is set to "WEEKLY". The value range is Sunday to Saturday.
  --frequency.fixed_rate
    optional    integer    body    This field is used when the field type is FINXED_RATE. (When the unit of fixed_rate_unit is minute, the maximum value is 60; when the unit of fixed_rate_unit is hour, the maximum value is 24.)
  --frequency.fixed_rate_unit
    optional    string    body    Indicates the time unit.
  --frequency.hour_of_day
    optional    integer    body    This field is used when the field type is DAILY or WIKLY.
    
    DAILY：minimum ：0，maximum ：23
    WEEKLY：minimum ：0，maximum ：23
  --is_css_sql
    optional    boolean    body    Indicates whether to query the pipe character SQL.
  --recovery_policy
    optional    integer    body    Restoration policy period. The default value is 3.
  --sql_alarm_level
    optional    string    body    Alarm Severity
  --sql_alarm_rule_description
    optional    string    body    SQL Alarm Description
  --sql_requests.[N].custom_date.end
    optional    integer    body    -
  --sql_requests.[N].custom_date.end_unit
    optional    string    body    -
  --sql_requests.[N].custom_date.start
    optional    integer    body    -
  --sql_requests.[N].custom_date.start_unit
    optional    string    body    -
  --sql_requests.[N].is_time_range_relative
    optional    boolean    body    -
  --sql_requests.[N].log_group_name
    optional    string    body    Log Group Name
  --sql_requests.[N].log_stream_name
    optional    string    body    Log Stream Name
  --sql_requests.[N].search_time_range
    optional    integer    body    Querying the Time Range of the Latest Data During Task Execution (When search_time_range_unit is set to minute, the maximum value is 60; when search_time_range_unit is set to hour, the maximum value is 24.)
  --sql_requests.[N].search_time_range_unit
    optional    string    body    Query Time Unit
  --tags.[N].key
    optional    string    body    -
  --tags.[N].value
    optional    string    body    -
  --trigger_condition_count
    optional    integer    body    Triggering condition:number of triggering times. The default value is 1.
  --trigger_condition_frequency
    optional    integer    body    Triggering condition:triggering period. The default value is 1.
  --whether_recovery_policy
    optional    boolean    body    Indicates whether to enable the recovery notification function. The default value is false.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud LTS CreateSqlAlarmRule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud LTS CreateSqlAlarmRule --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "alarm_action_rule_name": "value",
    "condition_expression": "value",
    "condition_expressions": [
      {
        "alarm_level": "value",
        "condition_expression": "value"
      }
    ],
    "domain_id": "value",
    "enterprise_project_id": "value",
    "frequency": {
      "cron_expr": "value",
      "day_of_week": 1,
      "fixed_rate": 1,
      "fixed_rate_unit": "value",
      "hour_of_day": 1,
      "type": "value"
    },
    "is_css_sql": true,
    "notification_frequency": 1,
    "recovery_policy": 1,
    "sql_alarm_level": "value",
    "sql_alarm_rule_description": "value",
    "sql_alarm_rule_name": "value",
    "sql_requests": [
      {
        "custom_date": {
          "end": 1,
          "end_unit": "value",
          "start": 1,
          "start_unit": "value"
        },
        "is_time_range_relative": true,
        "log_group_id": "value",
        "log_group_name": "value",
        "log_stream_id": "value",
        "log_stream_name": "value",
        "search_time_range": 1,
        "search_time_range_unit": "value",
        "sql": "value"
      }
    ],
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "trigger_condition_count": 1,
    "trigger_condition_frequency": 1,
    "whether_recovery_policy": true
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud LTS CreateSqlAlarmRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  sql_alarm_rule_id
    string    Alarm rule ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "sql_alarm_rule_id": "string"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "LTS.2005",
  "error_msg": "Alarm rule params validator error."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "LTS.2001",
  "error_msg": "Failed to create alarm rule."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

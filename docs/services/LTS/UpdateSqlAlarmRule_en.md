# UpdateSqlAlarmRule

This interface is used to modify SQL alarms.

- Service: LTS (LTS)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/lts/alarms/sql-alarm-rule`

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
  --sql_alarm_rule_id
    required    string    body    SQL alarm ID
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
  --alarm_rule_alias
    optional    string    body    Rule Name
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

Run `hcloud LTS UpdateSqlAlarmRule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud LTS UpdateSqlAlarmRule --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "alarm_action_rule_name": "value",
    "alarm_rule_alias": "value",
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
    "sql_alarm_rule_id": "value",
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
hcloud LTS UpdateSqlAlarmRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  alarm_action_rule_name
    string    Notification frequency, in minutes.
    >Either alarm_action_rule_name or notification_save_rule can be set. If both alarm_action_rule_name and notification_save_rule are set, alarm_action_rule_name is preferred.
  alarm_rule_alias
    string    Rule Name
  condition_expression
    string    Condition expression
  condition_expressions
    array    -
  condition_expressions.alarm_level
    string    -
  condition_expressions.condition_expression
    string    -
  create_time
    integer    -
  domain_id
    string    domainId
  frequency
    string    Alarm statistics period
  frequency.cron_expr
    string    This field is used when type is set to CRON.
  frequency.day_of_week
    integer    This field is used when the field type is set to "WEEKLY". The value range is Sunday to Saturday.
  frequency.fixed_rate
    integer    This field is used when the field type is FINXED_RATE. (When the unit of fixed_rate_unit is minute, the maximum value is 60; when the unit of fixed_rate_unit is hour, the maximum value is 24.)
  frequency.fixed_rate_unit
    string    Enumerated value of the time unit
  frequency.hour_of_day
    integer    This field is used when the field type is DAILY or WIKLY.
  frequency.type
    string    Time type.
  is_css_sql
    boolean    Indicates whether to query the pipe character SQL.
  notification_frequency
    integer    Notification frequency, in minutes
  projectId
    string    Project ID
  recovery_policy
    integer    -
  sql_alarm_level
    string    Alarm Severity
  sql_alarm_rule_description
    string    SQL Alarm Description
  sql_alarm_rule_id
    string    SQL alarm rule ID
  sql_alarm_rule_name
    string    SQL Alarm Name
  sql_alarm_send
    boolean    Whether to send
  sql_requests
    array    SQL Details
  sql_requests.custom_date
    string    -
  sql_requests.custom_date.end
    integer    -
  sql_requests.custom_date.end_unit
    string    -
  sql_requests.custom_date.start
    integer    -
  sql_requests.custom_date.start_unit
    string    -
  sql_requests.is_time_range_relative
    boolean    -
  sql_requests.log_group_id
    string    -
  sql_requests.log_group_name
    string    -
  sql_requests.log_group_name_alias
    string    -
  sql_requests.log_stream_id
    string    -
  sql_requests.log_stream_name
    string    -
  sql_requests.log_stream_name_alias
    string    -
  sql_requests.search_time_range
    integer    -
  sql_requests.search_time_range_unit
    string    -
  sql_requests.sql
    string    -
  sql_requests.sql_request_title
    string    -
  tags
    array    -
  tags.key
    string    -
  tags.value
    string    -
  trigger_condition_count
    integer    -
  trigger_condition_frequency
    integer    -
  update_time
    integer    -
  whether_recovery_policy
    boolean    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "alarm_action_rule_name": "string",
  "alarm_rule_alias": "string",
  "condition_expression": "string",
  "condition_expressions": [
    {
      "alarm_level": "string",
      "condition_expression": "string"
    }
  ],
  "create_time": 0,
  "domain_id": "string",
  "frequency": {
    "cron_expr": "string",
    "day_of_week": 0,
    "fixed_rate": 0,
    "fixed_rate_unit": "minute",
    "hour_of_day": 0,
    "type": "CRON"
  },
  "is_css_sql": true,
  "notification_frequency": 0,
  "projectId": "string",
  "recovery_policy": 0,
  "sql_alarm_level": "Info",
  "sql_alarm_rule_description": "string",
  "sql_alarm_rule_id": "string",
  "sql_alarm_rule_name": "string",
  "sql_alarm_send": true,
  "sql_requests": [
    {
      "custom_date": {
        "end": 0,
        "end_unit": "string",
        "start": 0,
        "start_unit": "string"
      },
      "is_time_range_relative": true,
      "log_group_id": "string",
      "log_group_name": "string",
      "log_group_name_alias": "string",
      "log_stream_id": "string",
      "log_stream_name": "string",
      "log_stream_name_alias": "string",
      "search_time_range": 0,
      "search_time_range_unit": "string",
      "sql": "string",
      "sql_request_title": "string"
    }
  ],
  "tags": [
    {
      "key": "",
      "value": ""
    }
  ],
  "trigger_condition_count": 0,
  "trigger_condition_frequency": 0,
  "update_time": 0,
  "whether_recovery_policy": true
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
  "error_code": "LTS.2003",
  "error_msg": "Failed to update alarm rule."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

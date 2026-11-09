# ListSqlAlarmRules

This interface is used to query SQL alarms.

- Service: LTS (LTS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/lts/alarms/sql-alarm-rule`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud LTS ListSqlAlarmRules --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  sql_alarm_rules
    array    SQL Alarm
  sql_alarm_rules.alarm_action_rule_name
    string    Alarm Action Rule Name
    >Either alarm_action_rule_name or notification_save_rule can be set. If both alarm_action_rule_name and notification_save_rule are set, alarm_action_rule_name is preferred.
  sql_alarm_rules.condition_expression
    string    Condition expression
  sql_alarm_rules.condition_expressions
    array    -
  sql_alarm_rules.condition_expressions.alarm_level
    string    -
  sql_alarm_rules.condition_expressions.condition_expression
    string    -
  sql_alarm_rules.create_time
    integer    Creation time (mstamp)
  sql_alarm_rules.domain_id
    string    domainId
  sql_alarm_rules.frequency
    string    Alarm statistics period
  sql_alarm_rules.frequency.cron_expr
    string    This field is used when type is set to CRON.
  sql_alarm_rules.frequency.day_of_week
    integer    This field is used when the field type is set to "WEEKLY". The value range is Sunday to Saturday.
  sql_alarm_rules.frequency.fixed_rate
    integer    This field is used when the field type is FINXED_RATE. (When the unit of fixed_rate_unit is minute, the maximum value is 60; when the unit of fixed_rate_unit is hour, the maximum value is 24.)
  sql_alarm_rules.frequency.fixed_rate_unit
    string    Enumerated value of the time unit
  sql_alarm_rules.frequency.hour_of_day
    integer    This field is used when the field type is DAILY or WIKLY.
  sql_alarm_rules.frequency.type
    string    Time type.
  sql_alarm_rules.is_css_sql
    boolean    Indicates whether to query the pipe character SQL
  sql_alarm_rules.notification_frequency
    integer    Notification frequency, in minutes.
  sql_alarm_rules.recovery_policy
    integer    Restoration policy period. The default value is 3.
  sql_alarm_rules.sql_alarm_level
    string    Alarm Severity
  sql_alarm_rules.sql_alarm_rule_description
    string    SQL Alarm Description
  sql_alarm_rules.sql_alarm_rule_id
    string    SQL alarm rule ID
  sql_alarm_rules.sql_alarm_rule_name
    string    SQL Alarm Name
  sql_alarm_rules.sql_requests
    array    SQL Details
  sql_alarm_rules.sql_requests.custom_date
    string    -
  sql_alarm_rules.sql_requests.custom_date.end
    integer    -
  sql_alarm_rules.sql_requests.custom_date.end_unit
    string    -
  sql_alarm_rules.sql_requests.custom_date.start
    integer    -
  sql_alarm_rules.sql_requests.custom_date.start_unit
    string    -
  sql_alarm_rules.sql_requests.is_time_range_relative
    boolean    -
  sql_alarm_rules.sql_requests.log_group_id
    string    -
  sql_alarm_rules.sql_requests.log_group_name
    string    -
  sql_alarm_rules.sql_requests.log_group_name_alias
    string    -
  sql_alarm_rules.sql_requests.log_stream_id
    string    -
  sql_alarm_rules.sql_requests.log_stream_name
    string    -
  sql_alarm_rules.sql_requests.log_stream_name_alias
    string    -
  sql_alarm_rules.sql_requests.search_time_range
    integer    -
  sql_alarm_rules.sql_requests.search_time_range_unit
    string    -
  sql_alarm_rules.sql_requests.sql
    string    -
  sql_alarm_rules.sql_requests.sql_request_title
    string    -
  sql_alarm_rules.status
    string    Alarm Status
  sql_alarm_rules.tags
    array    -
  sql_alarm_rules.tags.key
    string    -
  sql_alarm_rules.tags.value
    string    -
  sql_alarm_rules.template_name
    string    Message Template Name
  sql_alarm_rules.topics
    array    Subject Information
  sql_alarm_rules.topics.display_name
    string    Display name of a topic, which is displayed as the email sender when an email message is pushed.
  sql_alarm_rules.topics.name
    string    Subject Name
  sql_alarm_rules.topics.push_policy
    integer    Message push policy
  sql_alarm_rules.topics.topic_urn
    string    Unique resource ID of a topic.
  sql_alarm_rules.trigger_condition_count
    integer    Triggering condition:triggering period. The default value is 1.
  sql_alarm_rules.trigger_condition_frequency
    integer    Triggering condition:triggering period. The default value is 1
  sql_alarm_rules.update_time
    integer    Update Time (mstamp)
  sql_alarm_rules.whether_recovery_policy
    boolean    Indicates whether to enable the recovery notification function. The default value is false.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "sql_alarm_rules": [
    {
      "alarm_action_rule_name": "string",
      "condition_expression": "string",
      "condition_expressions": [
        {
          "alarm_level": "string",
          "condition_expression": "string"
        }
      ],
      "create_time": 1628327321403,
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
      "recovery_policy": 0,
      "sql_alarm_level": "Info",
      "sql_alarm_rule_description": "string",
      "sql_alarm_rule_id": "string",
      "sql_alarm_rule_name": "string",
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
      "status": "RUNNING Enabled",
      "tags": [
        {
          "key": "",
          "value": ""
        }
      ],
      "template_name": "string",
      "topics": [
        {
          "display_name": "string",
          "name": "string",
          "push_policy": 0,
          "topic_urn": "string"
        }
      ],
      "trigger_condition_count": 0,
      "trigger_condition_frequency": 0,
      "update_time": 1628327321403,
      "whether_recovery_policy": true
    }
  ]
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "LTS.2008",
  "error_msg": "Find Alarm rule failed."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# ListKeywordsAlarmRules

This interface is used to query keyword alarms.

- Service: LTS (LTS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/lts/alarms/keywords-alarm-rule`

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
hcloud LTS ListKeywordsAlarmRules --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  keywords_alarm_rules
    array    project ID
  keywords_alarm_rules.alarm_action_rule_name
    string    Alarm Action Rule Name
    >Either alarm_action_rule_name or notification_save_rule can be set. If both alarm_action_rule_name and notification_save_rule are set, alarm_action_rule_name is preferred.
  keywords_alarm_rules.condition_expression
    string    conditions
  keywords_alarm_rules.create_time
    integer    Creation time (mstamp)
  keywords_alarm_rules.domain_id
    string    domainId
  keywords_alarm_rules.frequency
    string    Alarm statistics period
  keywords_alarm_rules.frequency.cron_expr
    string    This field is used when type is set to CRON.
  keywords_alarm_rules.frequency.day_of_week
    integer    This field is used when type is set to WEEKLY (from Sunday to Saturday).
  keywords_alarm_rules.frequency.fixed_rate
    integer    This parameter is used when type is set to FIXED_RATE. (When the unit of fixed_rate_unit is minute, the maximum value is 60. When the unit of fixed_rate_unit is hour, the maximum value is 24.)
  keywords_alarm_rules.frequency.fixed_rate_unit
    string    unit of time
  keywords_alarm_rules.frequency.hour_of_day
    integer    This field is used when type is set to DAILY or WEEKLY.
  keywords_alarm_rules.frequency.type
    string    Time Type
  keywords_alarm_rules.keywords_alarm_level
    string    Alarm Severity
  keywords_alarm_rules.keywords_alarm_rule_description
    string    Keyword Alarm Description
  keywords_alarm_rules.keywords_alarm_rule_id
    string    Keyword alarm ID
  keywords_alarm_rules.keywords_alarm_rule_name
    string    Keyword Alarm name
  keywords_alarm_rules.keywords_requests
    array    Keyword Details
  keywords_alarm_rules.keywords_requests.condition
    string    -
  keywords_alarm_rules.keywords_requests.conditions
    array    -
  keywords_alarm_rules.keywords_requests.conditions.alarm_level
    string    **Parameter description:**
    Alarm level.
    **Constraints:**
    N/A.
    **Value range:**
    - Info
    - Minor
    - Major
    - Critical
    **Default value:**
    N/A.
  keywords_alarm_rules.keywords_requests.conditions.condition
    string    **Parameter description:**
    Trigger condition. An alarm is triggered when this condition is met.
    **Constraints:**
    N/A.
    **Value range:**
    N/A.
    **Default value:**
    N/A.
  keywords_alarm_rules.keywords_requests.conditions.number
    integer    **Parameter description:**
    Number of matches. An alarm is triggered when the number of logs returned by the keyword search reaches the specified number.
    **Constraints:**
    N/A.
    **Value range:**
    N/A.
    **Default value:**
    N/A.
  keywords_alarm_rules.keywords_requests.custom_date
    string    -
  keywords_alarm_rules.keywords_requests.custom_date.end
    integer    -
  keywords_alarm_rules.keywords_requests.custom_date.end_unit
    string    -
  keywords_alarm_rules.keywords_requests.custom_date.start
    integer    -
  keywords_alarm_rules.keywords_requests.custom_date.start_unit
    string    -
  keywords_alarm_rules.keywords_requests.eps_id
    string    -
  keywords_alarm_rules.keywords_requests.is_time_range_relative
    boolean    -
  keywords_alarm_rules.keywords_requests.keywords
    string    -
  keywords_alarm_rules.keywords_requests.log_group_id
    string    -
  keywords_alarm_rules.keywords_requests.log_group_name
    string    -
  keywords_alarm_rules.keywords_requests.log_group_name_alias
    string    -
  keywords_alarm_rules.keywords_requests.log_stream_id
    string    -
  keywords_alarm_rules.keywords_requests.log_stream_name
    string    -
  keywords_alarm_rules.keywords_requests.log_stream_name_alias
    string    -
  keywords_alarm_rules.keywords_requests.number
    integer    -
  keywords_alarm_rules.keywords_requests.search_time_range
    integer    -
  keywords_alarm_rules.keywords_requests.search_time_range_unit
    string    -
  keywords_alarm_rules.keywords_requests.time_range
    string    -
  keywords_alarm_rules.keywords_requests.time_range.end_time
    integer    Search end time (UTC, in ms).
  keywords_alarm_rules.keywords_requests.time_range.end_time_lt
    boolean    Indicates whether to include the search end time. The default value is false.
  keywords_alarm_rules.keywords_requests.time_range.sql_time_zone
    string    Time zone information. The default value is UTC.
  keywords_alarm_rules.keywords_requests.time_range.start_time
    integer    Search start time (UTC, in ms).
  keywords_alarm_rules.keywords_requests.time_range.start_time_gt
    boolean    Indicates whether to include the start time. The default value is false.
  keywords_alarm_rules.notification_frequency
    integer    Notification frequency, in minutes.
  keywords_alarm_rules.projectId
    string    Project ID
  keywords_alarm_rules.recovery_policy
    integer    Restoration policy period. The default value is 3.
  keywords_alarm_rules.status
    string    Alarm Status
  keywords_alarm_rules.tags
    array    -
  keywords_alarm_rules.tags.key
    string    -
  keywords_alarm_rules.tags.value
    string    -
  keywords_alarm_rules.trigger_condition_count
    integer    Triggering condition:triggering period. The default value is 1.
  keywords_alarm_rules.trigger_condition_frequency
    integer    Triggering condition:number of triggering times. The default value is 1.
  keywords_alarm_rules.update_time
    integer    Update Time (mstamp)
  keywords_alarm_rules.whether_recovery_policy
    boolean    Indicates whether to enable the recovery notification function. The default value is false.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "keywords_alarm_rules": [
    {
      "alarm_action_rule_name": "string",
      "condition_expression": "string",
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
      "keywords_alarm_level": "Info",
      "keywords_alarm_rule_description": "string",
      "keywords_alarm_rule_id": "string",
      "keywords_alarm_rule_name": "string",
      "keywords_requests": [
        {
          "condition": "string",
          "conditions": [
            {
              "alarm_level": "CRITICAL",
              "condition": "cpu_usage \u003e 80",
              "number": 5
            }
          ],
          "custom_date": {
            "end": 0,
            "end_unit": "string",
            "start": 0,
            "start_unit": "string"
          },
          "eps_id": "string",
          "is_time_range_relative": true,
          "keywords": "string",
          "log_group_id": "string",
          "log_group_name": "string",
          "log_group_name_alias": "string",
          "log_stream_id": "string",
          "log_stream_name": "string",
          "log_stream_name_alias": "string",
          "number": 0,
          "search_time_range": 0,
          "search_time_range_unit": "string",
          "time_range": {
            "end_time": 0,
            "end_time_lt": true,
            "sql_time_zone": "string",
            "start_time": 0,
            "start_time_gt": true
          }
        }
      ],
      "notification_frequency": 0,
      "projectId": "string",
      "recovery_policy": 0,
      "status": "RUNNING  Enabled",
      "tags": [
        {
          "key": "",
          "value": ""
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

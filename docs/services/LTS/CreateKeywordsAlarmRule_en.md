# CreateKeywordsAlarmRule

This interface is used to create keyword alarms. Currently, each account can create a maximum of 200 keyword alarms and SQL alarms.

- Service: LTS (LTS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/lts/alarms/keywords-alarm-rule`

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
    required    string    body    Time Type
  --keywords_alarm_level
    required    string    body    Alarm Severity
  --keywords_alarm_rule_name
    required    string    body    Keyword:Alarm name
    
    >Cannot start with a dot or underscore or end with a dot.
  --keywords_requests.[N].condition
    required    string    body    condition
  --keywords_requests.[N].keywords
    required    string    body    key word
  --keywords_requests.[N].log_group_id
    required    string    body    Log group ID
  --keywords_requests.[N].log_stream_id
    required    string    body    Log stream ID
  --keywords_requests.[N].number
    required    integer    body    line number
  --keywords_requests.[N].search_time_range
    required    integer    body    Time range for querying the latest data during task execution. The maximum value is 60.
  --keywords_requests.[N].search_time_range_unit
    required    string    body    Query Time Unit
  --notification_frequency
    required    integer    body    Notification frequency, in minutes.
  --alarm_action_rule_name
    optional    string    body    Alarm Action Rule Name
    >Either alarm_action_rule_name or notification_save_rule can be set. If both alarm_action_rule_name and notification_save_rule are set, alarm_action_rule_name is preferred.
  --enterprise_project_id
    optional    string    body    -
  --frequency.cron_expr
    optional    string    body    This field is used when type is set to CRON.
  --frequency.day_of_week
    optional    integer    body    This field is used when type is set to WEEKLY (from Sunday to Saturday).
  --frequency.fixed_rate
    optional    integer    body    This parameter is used when type is set to FIXED_RATE. (When the unit of fixed_rate_unit is minute, the maximum value is 60. When the unit of fixed_rate_unit is hour, the maximum value is 24.)
  --frequency.fixed_rate_unit
    optional    string    body    unit of time
  --frequency.hour_of_day
    optional    integer    body    This field is used when type is set to DAILY or WEEKLY.
  --keywords_alarm_rule_description
    optional    string    body    Keyword Alarm Description
  --keywords_requests.[N].conditions.[N].alarm_level
    optional    string    body    **Parameter description:**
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
  --keywords_requests.[N].conditions.[N].condition
    optional    string    body    **Parameter description:**
    Trigger condition. An alarm is triggered when this condition is met.
    **Constraints:**
    N/A.
    **Value range:**
    N/A.
    **Default value:**
    N/A.
  --keywords_requests.[N].conditions.[N].number
    optional    integer    body    **Parameter description:**
    Number of matches. An alarm is triggered when the number of logs returned by the keyword search reaches the specified number.
    **Constraints:**
    N/A.
    **Value range:**
    N/A.
    **Default value:**
    N/A.
  --keywords_requests.[N].custom_date.end
    optional    integer    body    -
  --keywords_requests.[N].custom_date.end_unit
    optional    string    body    -
  --keywords_requests.[N].custom_date.start
    optional    integer    body    -
  --keywords_requests.[N].custom_date.start_unit
    optional    string    body    -
  --keywords_requests.[N].is_time_range_relative
    optional    boolean    body    -
  --keywords_requests.[N].log_group_name
    optional    string    body    Log Group Name
  --keywords_requests.[N].log_stream_name
    optional    string    body    Log Stream Name
  --recovery_policy
    optional    integer    body    Restoration policy period. The default value is 3.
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

Run `hcloud LTS CreateKeywordsAlarmRule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud LTS CreateKeywordsAlarmRule --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "alarm_action_rule_name": "value",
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
    "keywords_alarm_level": "value",
    "keywords_alarm_rule_description": "value",
    "keywords_alarm_rule_name": "value",
    "keywords_requests": [
      {
        "condition": "value",
        "conditions": [
          {
            "alarm_level": "CRITICAL",
            "condition": "cpu_usage \u003e 80",
            "number": 5
          }
        ],
        "custom_date": {
          "end": 1,
          "end_unit": "value",
          "start": 1,
          "start_unit": "value"
        },
        "is_time_range_relative": true,
        "keywords": "value",
        "log_group_id": "value",
        "log_group_name": "value",
        "log_stream_id": "value",
        "log_stream_name": "value",
        "number": 1,
        "search_time_range": 1,
        "search_time_range_unit": "value"
      }
    ],
    "notification_frequency": 1,
    "recovery_policy": 1,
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
hcloud LTS CreateKeywordsAlarmRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  keywords_alarm_rule_id
    string    Alarm rule ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "keywords_alarm_rule_id": "string"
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

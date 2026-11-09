# UpdateKeywordsAlarmRule

This interface is used to modify keyword alarms.

- Service: LTS (LTS)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/lts/alarms/keywords-alarm-rule`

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
  --keywords_alarm_rule_id
    required    string    body    Keyword:alarm rule ID
  --keywords_alarm_rule_name
    required    string    body    Keyword:Alarm name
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
  --alarm_rule_alias
    optional    string    body    Rule Name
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

Run `hcloud LTS UpdateKeywordsAlarmRule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud LTS UpdateKeywordsAlarmRule --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "alarm_action_rule_name": "value",
    "alarm_rule_alias": "value",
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
    "keywords_alarm_rule_id": "value",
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
hcloud LTS UpdateKeywordsAlarmRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  alarm_action_rule_name
    string    Alarm Action Rule Name
    Either alarm_action_rule_name or notification_save_rule can be set. If both alarm_action_rule_name and notification_save_rule are set, alarm_action_rule_name is preferred.
  alarm_rule_alias
    string    rule name
  condition_expression
    string    Presentation of the situation
  create_time
    integer    Creation time (mstamp)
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
  keywords_alarm_level
    string    Alarm Severity
  keywords_alarm_rule_description
    string    Keyword Alarm Description
  keywords_alarm_rule_id
    string    Keyword alarm ID
  keywords_alarm_rule_name
    string    Keyword Alarm name
  keywords_alarm_send
    boolean    Whether to send
  keywords_requests
    array    Keyword Details
  keywords_requests.condition
    string    conditions
  keywords_requests.conditions
    array    **Parameter description:**
    Supports triggering alarms at different levels based on different conditions. When this parameter is used, the conditions specified here take precedence over the keywords_alarm_level parameter and the condition and number parameters in keywords_requests.
    **Constraints:**
    N/A.
  keywords_requests.conditions.alarm_level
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
  keywords_requests.conditions.condition
    string    **Parameter description:**
    Trigger condition. An alarm is triggered when this condition is met.
    **Constraints:**
    N/A.
    **Value range:**
    N/A.
    **Default value:**
    N/A.
  keywords_requests.conditions.number
    integer    **Parameter description:**
    Number of matches. An alarm is triggered when the number of logs returned by the keyword search reaches the specified number.
    **Constraints:**
    N/A.
    **Value range:**
    N/A.
    **Default value:**
    N/A.
  keywords_requests.custom_date
    string    -
  keywords_requests.custom_date.end
    integer    -
  keywords_requests.custom_date.end_unit
    string    -
  keywords_requests.custom_date.start
    integer    -
  keywords_requests.custom_date.start_unit
    string    -
  keywords_requests.eps_id
    string    **Parameter description:**
    Enterprise project ID.
    **Value range:**
    N/A.
  keywords_requests.is_time_range_relative
    boolean    -
  keywords_requests.keywords
    string    Keyword
  keywords_requests.log_group_id
    string    Log group ID.
  keywords_requests.log_group_name
    string    Log Group Name
  keywords_requests.log_group_name_alias
    string    **Parameter description:**
    Log group alias.
    **Value range:**
    N/A.
  keywords_requests.log_stream_id
    string    Log stream ID.
  keywords_requests.log_stream_name
    string    Log Stream Name
  keywords_requests.log_stream_name_alias
    string    **Parameter description:**
    Log stream alias.
    **Value range:**
    N/A.
  keywords_requests.number
    integer    Number of rows
  keywords_requests.search_time_range
    integer    Time range for querying the latest data during task execution. The maximum value is 60.
  keywords_requests.search_time_range_unit
    string    Query Time Unit
  keywords_requests.time_range
    string    **Parameter description:**
    Time range configuration.
    **Constraints:**
    This parameter is in the request body and uses JSON string format.
  keywords_requests.time_range.end_time
    integer    Search end time (UTC, in ms).
  keywords_requests.time_range.end_time_lt
    boolean    Indicates whether to include the search end time. The default value is false.
  keywords_requests.time_range.sql_time_zone
    string    Time zone information. The default value is UTC.
  keywords_requests.time_range.start_time
    integer    Search start time (UTC, in ms).
  keywords_requests.time_range.start_time_gt
    boolean    Indicates whether to include the start time. The default value is false.
  notification_frequency
    integer    Notification frequency, in minutes.
  projectId
    string    Project ID
  recovery_policy
    integer    -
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
    integer    Update Time (mstamp)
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
  "keywords_alarm_send": true,
  "keywords_requests": [
    {
      "condition": "\u003e=",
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

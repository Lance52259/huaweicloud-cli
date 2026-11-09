# AddOrUpdateMetricOrEventAlarmRule

This API is used to add or modify AOM 2.0 metric or event alarm rules.

- Service: AOM (AOM)
- API Version: v2
- Request: `POST /v4/{{project_id}}/alarm-rules`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Enterprise-Project-Id
    optional    string    header    Enterprise project ID. For details, see [Obtaining an Enterprise Project ID](aom_04_0024.xml).
    - To query the instances in an enterprise project, enter the enterprise project ID.
    - To query the instances in all enterprise projects, enter **all_granted_eps**.
  --action_id
    required    string    query    Alarm rule ID.
    - To add an alarm rule, enter **add-alarm-action**.
    - To modify an alarm rule, enter **update-alarm-action**.
  --alarm_rule_name
    required    string    body    Alarm rule name.
  --alarm_rule_type
    required    string    body    Alarm rule type.
    - metric: metric alarm rule
    - event: event alarm rule
  --alarm_notifications.bind_notification_rule_id
    optional    string    body    Alarm action rule ID.
    - If **notification_enable** is set to **true**, enter an alarm action rule ID.
    - If **notification_enable** is set to **false**, enter **""**.
  --alarm_notifications.notification_enable
    optional    boolean    body    Whether to enable the alarm notification rule.
    - If the notification type is **direct**, set this parameter to **true**.
    - If the notification type is **alarm_policy**, set this parameter to **false**.
    If both **notify_triggered** and **notify_resolved** are set to **false**, **notification_enable** must be set to **false**.
  --alarm_notifications.notification_type
    optional    string    body    Notification type.
    - direct: direct alarm reporting
    - alarm_policy: alarm reporting after noise reduction
  --alarm_notifications.notify_frequency
    optional    integer    body    Notification frequency.
    - If the notification type is **alarm_policy**, set this parameter to **-1**.
    - If the notification type is **direct**, set this parameter to any of the following:
    - 0: alarm sent only once
    - 300: every 5 minutes
    - 600: every 10 minutes
    - 900: every 15 minutes
    - 1800: every 30 minutes
    - 3600: every hour
    - 10800: every 3 hours
    - 21600: every 6 hours
    - 43200: every 12 hours
    - 86400: every day
  --alarm_notifications.notify_resolved
    optional    boolean    body    Whether to send a notification when an alarm is cleared.
    - true: Send a notification.
    - false: Do not send any notification.
  --alarm_notifications.notify_triggered
    optional    boolean    body    Whether to send a notification when an alarm is triggered.
    - true: Send a notification.
    - false: Do not send any notification.
  --alarm_notifications.route_group_enable
    optional    boolean    body    Whether to enable the alarm grouping rule.
    - If the notification type is set to **alarm_policy**, set this parameter to **true**.
    - If the notification type is set to **direct**, set this parameter to **false**.
    If both **notify_triggered** and **notify_resolved** are set to **false**, **route_group_enable** must be set to **false**.
  --alarm_notifications.route_group_rule
    optional    string    body    Alarm grouping rule name.
    - If **route_group_enable** is set to **true**, enter an alarm grouping rule name.
    - If **route_group_enable** is set to **false**, enter **""**.
  --alarm_rule_description
    optional    string    body    Alarm rule description.
  --alarm_rule_enable
    optional    boolean    body    Enabled or not.
  --alias
    optional    string    body    Alias of an alarm rule. Enter a maximum of 256 characters and do not start or end with any special character. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  --event_alarm_spec.alarm_rule_template_bind_enable
    optional    boolean    body    (Deprecated) Whether to bind an alarm rule template.
  --event_alarm_spec.alarm_rule_template_id
    optional    string    body    (Deprecated) ID of the alarm rule template.
  --event_alarm_spec.alarm_source
    optional    string    body    Alarm rule source.
    - systemEvent
    - customEvent
  --event_alarm_spec.event_source
    optional    string    body    Alarm source.
    - RDS
    - EVS
    - CCE
    - LTS
    - AOM
  --event_alarm_spec.monitor_objects.[N].{*}
    optional    string    body    Monitored object.
  --event_alarm_spec.trigger_conditions.[N].aggregation_window
    optional    integer    body    Monitoring period. Unit: second. For example, **3600** indicates 1 hour. If **trigger_type** is set to **immediately**, leave this parameter blank. If **trigger_type** is set to **accumulative**, this parameter is mandatory.
    Value range:
    5 minutes, 20 minutes, 1 hour, 4 hours, or 24 hours.
  --event_alarm_spec.trigger_conditions.[N].event_name
    optional    string    body    Event name.
  --event_alarm_spec.trigger_conditions.[N].frequency
    optional    string    body    Event alarm notification frequency. If **trigger_type** is set to **immediately**, the value of this parameter is **-1**.
    - -1: N/A.
    - 0: alarm sent only once.
    - 300: every 5 minutes.
    - 600: every 10 minutes.
    - 900: every 15 minutes.
    - 1800: every 30 minutes.
    - 3600: every hour.
    - 10800: every 3 hours.
    - 21600: every 6 hours.
    - 43200: every 12 hours.
    - 86400: every day.
  --event_alarm_spec.trigger_conditions.[N].operator
    optional    string    body    Operator. Options: **>**, **<**, **=**, **>=**, and **<=**. If **trigger_type** is set to **immediately**, leave this parameter blank. If **trigger_type** is set to **accumulative**, this parameter is mandatory.
  --event_alarm_spec.trigger_conditions.[N].thresholds.{*}
    optional    integer    body    Key-value pair. The key indicates the alarm severity while the value indicates the number of accumulated trigger times. If **trigger_type** is set to **immediately**, the value is **1**. If **trigger_type** is set to **accumulative**, the value ranges from 1 to 100. (This parameter is mandatory if **trigger_conditions** is specified.)
  --event_alarm_spec.trigger_conditions.[N].trigger_type
    optional    string    body    Trigger mode.
    - immediately: An alarm is triggered immediately if the alarm condition is met.
    - accumulative: An alarm is triggered if the alarm condition is met for a specified number of times.
  --metric_alarm_spec.alarm_rule_template_bind_enable
    optional    boolean    body    (Discarded) Whether to bind an alarm rule template.
  --metric_alarm_spec.alarm_rule_template_id
    optional    string    body    (Discarded) ID of the alarm rule template.
  --metric_alarm_spec.alarm_tags.[N].auto_tags.[N]
    optional    array<string>    body    Automatic tag.
  --metric_alarm_spec.alarm_tags.[N].custom_annotations.[N]
    optional    array<string>    body    Alarm annotation.
  --metric_alarm_spec.alarm_tags.[N].custom_tags.[N]
    optional    array<string>    body    Custom tag.
  --metric_alarm_spec.monitor_objects.[N].{*}
    optional    string    body    Monitored object.
  --metric_alarm_spec.monitor_type
    optional    string    body    Monitoring type.
    - all_metric: Select metrics from all metrics.
    - promql: Select metrics using PromQL.
    - resource (unavailable soon): Select metrics by resource type.
  --metric_alarm_spec.no_data_conditions.[N].no_data_alert_state
    optional    string    body    Status of the threshold rule when the data is insufficient. (If **notify_no_data** is set to **true**, this parameter is mandatory. If **notify_no_data** is set to **false**, leave this parameter blank.)
    - no_data: A notification indicating insufficient data is sent.
    - alerting: An alarm is triggered.
    - ok: No exception occurs.
    - pre_state: Retain the previous state.
  --metric_alarm_spec.no_data_conditions.[N].no_data_timeframe
    optional    integer    body    Number of consecutive periods without data. Value range: 1–5. (If **notify_no_data** is set to **true**, this parameter is mandatory. If **notify_no_data** is set to **false**, leave this parameter blank.)
  --metric_alarm_spec.no_data_conditions.[N].notify_no_data
    optional    boolean    body    Whether to take action when no data is reported. **true**: Enable the function. **false**: Disable the function.
  --metric_alarm_spec.recovery_conditions.recovery_timeframe
    optional    integer    body    Number of consecutive periods for which the trigger condition is not met to clear an alarm. Value range: 1–3. (If **recovery_timeframe** is specified, this parameter is mandatory.)
  --metric_alarm_spec.trigger_conditions.[N].aggregate_type
    optional    string    body    Aggregation mode.
    - by: not grouped
    - avg
    - max
    - min
    - sum
  --metric_alarm_spec.trigger_conditions.[N].aggregation_type
    optional    string    body    Statistical mode.
    - average
    - minimum
    - maximum
    - sum
    - sampleCount
  --metric_alarm_spec.trigger_conditions.[N].aggregation_window
    optional    string    body    Statistical period.
    - 15s
    - 30s
    - 1m
    - 5m
    - 15m
    - 1h
  --metric_alarm_spec.trigger_conditions.[N].aom_monitor_level
    optional    string    body    Monitoring layer.
  --metric_alarm_spec.trigger_conditions.[N].cmdb.app_id
    optional    string    body    Application ID.
  --metric_alarm_spec.trigger_conditions.[N].cmdb.node_ids.[N].node_id
    optional    string    body    Node ID.
  --metric_alarm_spec.trigger_conditions.[N].cmdb.node_ids.[N].node_type
    optional    string    body    Node type.
  --metric_alarm_spec.trigger_conditions.[N].expression
    optional    string    body    Expression of a combined operation.
  --metric_alarm_spec.trigger_conditions.[N].metric_labels.[N]
    optional    array<string>    body    Metric dimension.
  --metric_alarm_spec.trigger_conditions.[N].metric_name
    optional    string    body    Metric name.
  --metric_alarm_spec.trigger_conditions.[N].metric_namespace
    optional    string    body    Metric namespace.
  --metric_alarm_spec.trigger_conditions.[N].metric_query_mode
    optional    string    body    Metric query mode.
    - AOM: native AOM
    - PROM: AOM Prometheus
    - NATIVE_PROM: native Prometheus
  --metric_alarm_spec.trigger_conditions.[N].metric_statistic_method
    optional    string    body    Metric statistics method to be used when you select metrics from all metrics.
    - single: single metric
    - mix: multi-metric combined operations
  --metric_alarm_spec.trigger_conditions.[N].metric_unit
    optional    string    body    Metric unit.
  --metric_alarm_spec.trigger_conditions.[N].mix_promql
    optional    string    body    PromQL of a combined operation.
  --metric_alarm_spec.trigger_conditions.[N].operator
    optional    string    body    Operator. Options: **>**, **<**, **=**, **>=**, and **<=**.
  --metric_alarm_spec.trigger_conditions.[N].promql
    optional    string    body    Prometheus statement.
  --metric_alarm_spec.trigger_conditions.[N].promql_expr
    optional    string    body    Prometheus statement template.
  --metric_alarm_spec.trigger_conditions.[N].promql_for
    optional    string    body    Native Prometheus monitoring duration.
  --metric_alarm_spec.trigger_conditions.[N].query_match
    optional    string    body    Query filter criteria.
  --metric_alarm_spec.trigger_conditions.[N].query_param
    optional    object    body    Query parameters.
  --metric_alarm_spec.trigger_conditions.[N].thresholds.{*}
    optional    string    body    Key-value pair. The key indicates the alarm severity while the value indicates the alarm threshold.
  --metric_alarm_spec.trigger_conditions.[N].trigger_interval
    optional    string    body    Check interval.
    - If **trigger_type** is set to **HOURLY***, set this parameter to **""**.
    - If **trigger_type** is set to **DAILY**, set 00:00–23:00. Example: 03:00.
    - If **trigger_type** is set to **WEEKLY**, select a day in a week and then select 00:00–23:00. Example: **1 03:00" indicates 03:00 on every Monday.
    - If **trigger_type** is set to **CRON**, specify a standard cron expression.
    - If **trigger_type** is set to **FIXED_RATE**, select 15s, 30s, 1–59 min, or 1–24 h.
  --metric_alarm_spec.trigger_conditions.[N].trigger_times
    optional    integer    body    Number of consecutive periods.
  --metric_alarm_spec.trigger_conditions.[N].trigger_type
    optional    string    body    Trigger type.
    - FIXED_RATE: fixed interval
    - HOURLY: every hour
    - DAILY: every day
    - WEEKLY: every week
    - CRON: Cron expression
  --prom_instance_id
    optional    string    body    Prometheus instance ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AOM AddOrUpdateMetricOrEventAlarmRule/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AOM AddOrUpdateMetricOrEventAlarmRule/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "alarm_notifications": {
      "bind_notification_rule_id": "string",
      "notification_enable": true,
      "notification_type": "direct",
      "notify_frequency": 0,
      "notify_resolved": "",
      "notify_triggered": "",
      "route_group_enable": true,
      "route_group_rule": "string"
    },
    "alarm_rule_description": "string",
    "alarm_rule_enable": true,
    "alarm_rule_name": "string",
    "alarm_rule_type": "metric",
    "alias": "string",
    "event_alarm_spec": {
      "alarm_rule_template_bind_enable": true,
      "alarm_rule_template_id": "string",
      "alarm_source": "systemEvent",
      "event_source": "string",
      "monitor_objects": [
        {
          "{*}": "value"
        }
      ],
      "trigger_conditions": [
        {
          "aggregation_window": 0,
          "event_name": "string",
          "frequency": "string",
          "operator": "string",
          "thresholds": {
            "{*}": 1
          },
          "trigger_type": "immediately"
        }
      ]
    },
    "metric_alarm_spec": {
      "alarm_rule_template_bind_enable": true,
      "alarm_rule_template_id": "string",
      "alarm_tags": [
        {
          "auto_tags": [
            {}
          ],
          "custom_annotations": [
            {}
          ],
          "custom_tags": [
            {}
          ]
        }
      ],
      "monitor_objects": [
        {
          "{*}": "value"
        }
      ],
      "monitor_type": "all_metric",
      "no_data_conditions": [
        {
          "no_data_alert_state": "",
          "no_data_timeframe": 0,
          "notify_no_data": true
        }
      ],
      "recovery_conditions": {
        "recovery_timeframe": 0
      },
      "trigger_conditions": [
        {
          "aggregate_type": "by",
          "aggregation_type": "string",
          "aggregation_window": "string",
          "aom_monitor_level": "string",
          "cmdb": {
            "app_id": "string",
            "node_ids": [
              {
                "node_id": "string",
                "node_type": "string"
              }
            ]
          },
          "expression": "string",
          "metric_labels": [
            {}
          ],
          "metric_name": "string",
          "metric_namespace": "string",
          "metric_query_mode": "AOM",
          "metric_statistic_method": "single",
          "metric_unit": "string",
          "mix_promql": "string",
          "operator": "string",
          "promql": "string",
          "promql_expr": "string",
          "promql_for": "string",
          "query_match": "string",
          "query_param": {},
          "thresholds": {
            "{*}": "value"
          },
          "trigger_interval": "string",
          "trigger_times": 0,
          "trigger_type": "FIXED_RATE"
        }
      ]
    },
    "prom_instance_id": "string"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "action_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AOM AddOrUpdateMetricOrEventAlarmRule/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  error_code
    string    Error code.
  error_message
    string    Error message.
  alarm_rules.[N].alarm_rule_name
    string    Alarm rule name.
  alarm_rules.[N].result
    string    Whether an alarm rule is successfully added or modified.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "alarm_rules": [
    {
      "alarm_rule_name": "aom_alarm_rule",
      "result": "success"
    }
  ],
  "error_code": "200",
  "error_message": "success"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "AOM.02021006",
  "error_msg": "This rule actionId is invalid",
  "error_type": "PARAM_INVALID",
  "trace_id": "58ef0f7c107a2b577f78b9cc7f48b46f"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "AOM.02021500",
  "error_msg": "internal server error",
  "error_type": "INTERNAL_SERVER_ERROR",
  "trace_id": ""
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

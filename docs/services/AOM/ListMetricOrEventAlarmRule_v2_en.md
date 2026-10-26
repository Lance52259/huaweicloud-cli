# ListMetricOrEventAlarmRule

This API is used to query AOM 2.0 metric or event alarm rules.

- Service: AOM (AOM)
- API Version: v2
- Request: `GET /v4/{{project_id}}/alarm-rules`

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
  --alarm_rule_status
    optional    string    query    Alarm rule status.
    - OK: normal
    - alarm: threshold-crossing
    - Effective: in use
    - Invalid: not in use
  --alarm_rule_type
    optional    string    query    Alarm rule type.
    - metric: metric alarm rule
    - event: event alarm rule
  --bind_notification_rule_id
    optional    string    query    Name of the bound alarm action rule.
  --event_severity
    optional    string    query    Alarm severity.
    - Critical
    - Major
    - Minor
    - Info
  --event_source
    optional    string    query    Source of an event alarm rule.
    - RDS
    - EVS
    - CCE
    - LTS
    - AOM
  --limit
    optional    string    query    Number of records that can be returned.
  --name
    optional    string    query    Alarm rule name.
  --offset
    optional    string    query    Start position for a pagination query, which must be a non-negative integer.
  --prom_instance_id
    optional    string    query    Prometheus instance ID.
  --related_cce_clusters
    optional    string    query    CCE cluster ID.
  --sort_by
    optional    string    query    Whether to sort alarms by alarm rule name or alarm creation time.
    - alarm_rule_name.asc
    - alarm_create_time.desc
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AOM ListMetricOrEventAlarmRule/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AOM ListMetricOrEventAlarmRule/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "alarm_rule_status": "value",
    "alarm_rule_type": "value",
    "bind_notification_rule_id": "value",
    "event_severity": "value",
    "event_source": "value",
    "limit": "value",
    "name": "value",
    "offset": "value",
    "prom_instance_id": "value",
    "related_cce_clusters": "value",
    "sort_by": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AOM ListMetricOrEventAlarmRule/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  alarm_rules.[N].alarm_create_time
    integer    Time when an alarm rule was created.
  alarm_rules.[N].alarm_update_time
    integer    Time when an alarm rule was modified.
  alarm_rules.[N].alarm_rule_name
    string    Alarm rule name.
  alarm_rules.[N].alarm_rule_id
    integer    Alarm rule ID.
  alarm_rules.[N].enterprise_project_id
    string    Enterprise project ID.
  alarm_rules.[N].prom_instance_id
    string    Prometheus instance ID.
  alarm_rules.[N].alarm_rule_description
    string    Alarm rule description.
  alarm_rules.[N].alarm_rule_enable
    boolean    Enabled or not.
  alarm_rules.[N].alarm_rule_status
    string    Alarm status.
    - OK: normal
    - alarm: threshold-crossing
    - Effective: in use
    - Invalid: not in use
  alarm_rules.[N].alarm_rule_type
    string    Rule type.
    - metric: metric alarm rule
    - event: event alarm rule
  alarm_rules.[N].metric_alarm_spec.monitor_type
    string    Monitoring type.
    - all_metric: Select metrics from all metrics.
    - promql: Select metrics using PromQL.
    - resource (unavailable soon): Select metrics by resource type.
  alarm_rules.[N].metric_alarm_spec.no_data_conditions.[N].no_data_timeframe
    integer    Number of consecutive periods without data. Value range: 1–5. (If **notify_no_data** is set to **true**, this parameter is mandatory. If **notify_no_data** is set to **false**, leave this parameter blank.)
  alarm_rules.[N].metric_alarm_spec.no_data_conditions.[N].no_data_alert_state
    string    Status of the threshold rule when the data is insufficient. (If **notify_no_data** is set to **true**, this parameter is mandatory. If **notify_no_data** is set to **false**, leave this parameter blank.)
    - no_data: A notification indicating insufficient data is sent.
    - alerting: An alarm is triggered.
    - ok: No exception occurs.
    - pre_state: Retain the previous state.
  alarm_rules.[N].metric_alarm_spec.no_data_conditions.[N].notify_no_data
    boolean    Whether to take action when no data is reported. **true**: Enable the function. **false**: Disable the function.
  alarm_rules.[N].metric_alarm_spec.alarm_tags.[N].auto_tags.[N]
    array<string>    Automatic tag.
  alarm_rules.[N].metric_alarm_spec.alarm_tags.[N].custom_tags.[N]
    array<string>    Custom tag.
  alarm_rules.[N].metric_alarm_spec.alarm_tags.[N].custom_annotations.[N]
    array<string>    Alarm annotation.
  alarm_rules.[N].metric_alarm_spec.monitor_objects.[N].{*}
    string    Monitored object.
  alarm_rules.[N].metric_alarm_spec.recovery_conditions.recovery_timeframe
    integer    Number of consecutive periods for which the trigger condition is not met to clear an alarm. Value range: 1–3. (If **recovery_timeframe** is specified, this parameter is mandatory.)
  alarm_rules.[N].metric_alarm_spec.trigger_conditions.[N].metric_query_mode
    string    Metric query mode.
    - AOM: native AOM
    - PROM: AOM Prometheus
    - NATIVE_PROM: native Prometheus
  alarm_rules.[N].metric_alarm_spec.trigger_conditions.[N].metric_namespace
    string    Metric namespace.
  alarm_rules.[N].metric_alarm_spec.trigger_conditions.[N].metric_name
    string    Metric name.
  alarm_rules.[N].metric_alarm_spec.trigger_conditions.[N].metric_unit
    string    Metric unit.
  alarm_rules.[N].metric_alarm_spec.trigger_conditions.[N].metric_labels.[N]
    array<string>    Metric dimension.
  alarm_rules.[N].metric_alarm_spec.trigger_conditions.[N].promql
    string    Prometheus statement.
  alarm_rules.[N].metric_alarm_spec.trigger_conditions.[N].promql_expr
    string    Prometheus statement template.
  alarm_rules.[N].metric_alarm_spec.trigger_conditions.[N].trigger_times
    integer    Number of consecutive periods.
  alarm_rules.[N].metric_alarm_spec.trigger_conditions.[N].trigger_interval
    string    Check interval.
    - If **trigger_type** is set to **HOURLY***, set this parameter to **""**.
    - If **trigger_type** is set to **DAILY**, set 00:00–23:00. Example: 03:00.
    - If **trigger_type** is set to **WEEKLY**, select a day in a week and then select 00:00–23:00. Example: **1 03:00" indicates 03:00 on every Monday.
    - If **trigger_type** is set to **CRON**, specify a standard cron expression.
    - If **trigger_type** is set to **FIXED_RATE**, select 15s, 30s, 1–59 min, or 1–24 h.
  alarm_rules.[N].metric_alarm_spec.trigger_conditions.[N].trigger_type
    string    Trigger type.
    - FIXED_RATE: fixed interval
    - HOURLY: every hour
    - DAILY: every day
    - WEEKLY: every week
    - CRON: Cron expression
  alarm_rules.[N].metric_alarm_spec.trigger_conditions.[N].promql_for
    string    Native Prometheus monitoring duration.
  alarm_rules.[N].metric_alarm_spec.trigger_conditions.[N].aggregation_type
    string    Statistical mode.
    - average
    - minimum
    - maximum
    - sum
    - sampleCount
  alarm_rules.[N].metric_alarm_spec.trigger_conditions.[N].operator
    string    Operator. Options: **>**, **<**, **=**, **>=**, and **<=**.
  alarm_rules.[N].metric_alarm_spec.trigger_conditions.[N].thresholds.{*}
    string    Key-value pair. The key indicates the alarm severity while the value indicates the alarm threshold.
  alarm_rules.[N].metric_alarm_spec.trigger_conditions.[N].aggregation_window
    string    Statistical period.
    - 15s
    - 30s
    - 1m
    - 5m
    - 15m
    - 1h
  alarm_rules.[N].metric_alarm_spec.trigger_conditions.[N].cmdb.app_id
    string    Application ID.
  alarm_rules.[N].metric_alarm_spec.trigger_conditions.[N].cmdb.node_ids.[N].node_type
    string    Node type.
  alarm_rules.[N].metric_alarm_spec.trigger_conditions.[N].cmdb.node_ids.[N].node_id
    string    Node ID.
  alarm_rules.[N].metric_alarm_spec.trigger_conditions.[N].query_match
    string    Query filter criteria.
  alarm_rules.[N].metric_alarm_spec.trigger_conditions.[N].query_param
    object    Query parameters.
  alarm_rules.[N].metric_alarm_spec.trigger_conditions.[N].aom_monitor_level
    string    Monitoring layer.
  alarm_rules.[N].metric_alarm_spec.trigger_conditions.[N].aggregate_type
    string    Aggregation mode.
    - by: not grouped
    - avg
    - max
    - min
    - sum
  alarm_rules.[N].metric_alarm_spec.trigger_conditions.[N].metric_statistic_method
    string    Metric statistics method to be used when you select metrics from all metrics.
    - single: single metric
    - mix: multi-metric combined operations
  alarm_rules.[N].metric_alarm_spec.trigger_conditions.[N].expression
    string    Expression of a combined operation.
  alarm_rules.[N].metric_alarm_spec.trigger_conditions.[N].mix_promql
    string    PromQL of a combined operation.
  alarm_rules.[N].metric_alarm_spec.alarm_rule_template_bind_enable
    boolean    (Discarded) Whether to bind an alarm rule template.
  alarm_rules.[N].metric_alarm_spec.alarm_rule_template_id
    string    (Discarded) ID of the alarm rule template.
  alarm_rules.[N].event_alarm_spec.alarm_source
    string    Alarm rule source.
    - systemEvent
    - customEvent
  alarm_rules.[N].event_alarm_spec.event_source
    string    Alarm source.
    - RDS
    - EVS
    - CCE
    - LTS
    - AOM
  alarm_rules.[N].event_alarm_spec.monitor_objects.[N].{*}
    string    Monitored object.
  alarm_rules.[N].event_alarm_spec.trigger_conditions.[N].event_name
    string    Event name.
  alarm_rules.[N].event_alarm_spec.trigger_conditions.[N].trigger_type
    string    Trigger mode.
    - immediately: An alarm is triggered immediately if the alarm condition is met.
    - accumulative: An alarm is triggered if the alarm condition is met for a specified number of times.
  alarm_rules.[N].event_alarm_spec.trigger_conditions.[N].aggregation_window
    integer    Monitoring period. Unit: second. For example, **3600** indicates 1 hour. If **trigger_type** is set to **immediately**, leave this parameter blank. If **trigger_type** is set to **accumulative**, this parameter is mandatory.
    Value range:
    5 minutes, 20 minutes, 1 hour, 4 hours, or 24 hours.
  alarm_rules.[N].event_alarm_spec.trigger_conditions.[N].operator
    string    Operator. Options: **>**, **<**, **=**, **>=**, and **<=**. If **trigger_type** is set to **immediately**, leave this parameter blank. If **trigger_type** is set to **accumulative**, this parameter is mandatory.
  alarm_rules.[N].event_alarm_spec.trigger_conditions.[N].thresholds.{*}
    integer    Key-value pair. The key indicates the alarm severity while the value indicates the number of accumulated trigger times. If **trigger_type** is set to **immediately**, the value is **1**. If **trigger_type** is set to **accumulative**, the value ranges from 1 to 100. (This parameter is mandatory if **trigger_conditions** is specified.)
  alarm_rules.[N].event_alarm_spec.trigger_conditions.[N].frequency
    string    Event alarm notification frequency. If **trigger_type** is set to **immediately**, the value of this parameter is **-1**.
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
  alarm_rules.[N].event_alarm_spec.alarm_rule_template_bind_enable
    boolean    (Deprecated) Whether to bind an alarm rule template.
  alarm_rules.[N].event_alarm_spec.alarm_rule_template_id
    string    (Deprecated) ID of the alarm rule template.
  alarm_rules.[N].alarm_notifications.notification_type
    string    Notification type.
    - direct: direct alarm reporting
    - alarm_policy: alarm reporting after noise reduction
  alarm_rules.[N].alarm_notifications.route_group_enable
    boolean    Whether to enable the alarm grouping rule.
    - If the notification type is set to **alarm_policy**, set this parameter to **true**.
    - If the notification type is set to **direct**, set this parameter to **false**.
    If both **notify_triggered** and **notify_resolved** are set to **false**, **route_group_enable** must be set to **false**.
  alarm_rules.[N].alarm_notifications.route_group_rule
    string    Alarm grouping rule name.
    - If **route_group_enable** is set to **true**, enter an alarm grouping rule name.
    - If **route_group_enable** is set to **false**, enter **""**.
  alarm_rules.[N].alarm_notifications.notification_enable
    boolean    Whether to enable the alarm notification rule.
    - If the notification type is **direct**, set this parameter to **true**.
    - If the notification type is **alarm_policy**, set this parameter to **false**.
    If both **notify_triggered** and **notify_resolved** are set to **false**, **notification_enable** must be set to **false**.
  alarm_rules.[N].alarm_notifications.bind_notification_rule_id
    string    Alarm action rule ID.
    - If **notification_enable** is set to **true**, enter an alarm action rule ID.
    - If **notification_enable** is set to **false**, enter **""**.
  alarm_rules.[N].alarm_notifications.notify_resolved
    boolean    Whether to send a notification when an alarm is cleared.
    - true: Send a notification.
    - false: Do not send any notification.
  alarm_rules.[N].alarm_notifications.notify_triggered
    boolean    Whether to send a notification when an alarm is triggered.
    - true: Send a notification.
    - false: Do not send any notification.
  alarm_rules.[N].alarm_notifications.notify_frequency
    integer    Notification frequency.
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
  alarm_rules.[N].user_id
    string    User ID.
  metadata
    object    Metadata information.
  count
    integer    Number of alarm rules.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "alarm_rules": [
    {
      "alarm_create_time": 1713929265429,
      "alarm_notifications": {
        "bind_notification_rule_id": "aom_notification_rule",
        "notification_enable": true,
        "notification_type": "direct",
        "notify_frequency": -1,
        "notify_resolved": false,
        "notify_triggered": false,
        "route_group_enable": false,
        "route_group_rule": ""
      },
      "alarm_rule_description": "",
      "alarm_rule_enable": true,
      "alarm_rule_id": 0,
      "alarm_rule_name": "aom_alarm_rule",
      "alarm_rule_status": "Effective",
      "alarm_rule_type": "event",
      "alarm_update_time": 0,
      "enterprise_project_id": "0",
      "event_alarm_spec": {
        "alarm_rule_template_bind_enable": false,
        "alarm_rule_template_id": "",
        "alarm_source": "systemEvent",
        "event_source": "CCE",
        "monitor_objects": [
          {
            "clusterId": "a4****6b-f**9-1**e-a**d-02****10***a",
            "event_type": "event"
          }
        ],
        "trigger_conditions": [
          {
            "aggregation_window": 300,
            "event_name": "",
            "frequency": "1",
            "operator": "\u003e=",
            "thresholds": {
              "Critical": 2
            },
            "trigger_type": "immediately"
          }
        ]
      },
      "user_id": "2a****56****48****73****1b****cf"
    },
    {
      "alarm_create_time": 1711458243395,
      "alarm_notifications": {
        "bind_notification_rule_id": "",
        "notification_enable": false,
        "notification_type": "direct",
        "notify_frequency": 0,
        "notify_resolved": false,
        "notify_triggered": false,
        "route_group_enable": false,
        "route_group_rule": ""
      },
      "alarm_rule_description": "",
      "alarm_rule_enable": false,
      "alarm_rule_id": 1,
      "alarm_rule_name": "aom_alarm_rule_1",
      "alarm_rule_status": "Invalid",
      "alarm_rule_type": "metric",
      "alarm_update_time": 0,
      "enterprise_project_id": "0",
      "metric_alarm_spec": {
        "alarm_rule_template_bind_enable": false,
        "alarm_rule_template_id": "",
        "alarm_tags": [
          {
            "auto_tags": [],
            "custom_annotations": [],
            "custom_tags": []
          }
        ],
        "monitor_objects": [],
        "monitor_type": "all_metric",
        "no_data_conditions": [
          {
            "no_data_timeframe": 0,
            "notify_no_data": false
          }
        ],
        "recovery_conditions": {
          "recovery_timeframe": 1
        },
        "trigger_conditions": [
          {
            "aggregate_type": "by",
            "aggregation_type": "average",
            "aggregation_window": "30s",
            "aom_monitor_level": "",
            "cmdb": {
              "app_id": "",
              "node_ids": []
            },
            "expression": "",
            "metric_labels": [],
            "metric_name": "container_memory_rss",
            "metric_namespace": "",
            "metric_query_mode": "PROM",
            "metric_statistic_method": "single",
            "metric_unit": "",
            "mix_promql": "",
            "operator": "\u003e",
            "promql": "label_replace(container_memory_rss{node=\"172.**.**.206\"},\"__name__\",\"container_memory_rss\",\"\",\"\") or label_replace(avg_over_time(container_memory_rss{node=\"172.**.**.206\"}[29999ms]),\"__name__\",\"container_memory_rss\",\"\",\"\")",
            "promql_for": "1m",
            "query_match": "[{\"conditionList\":[{\"name\":\"172.**.**.206\"},{\"name\":\"172.**.**.133\"}],\"addMode\":\"first\",\"conditionValue\":[{\"name\":\"172.**.**.206\"}],\"id\":\"first\",\"conditionCompare\":\"=\",\"dimension\":\"node\"}]",
            "query_param": {
              "apmMetricReg": "",
              "code": "a"
            },
            "thresholds": {
              "Critical": "1"
            },
            "trigger_interval": "15s",
            "trigger_times": 1,
            "trigger_type": "FIXED_RATE"
          }
        ]
      },
      "prom_instance_id": "90e***88-1**4-4**9-9**3-1f*******cd3",
      "user_id": "2a****56****48****73****1b****cf"
    }
  ],
  "count": 29,
  "metadata": {
    "alarm_rule_template_id": [],
    "bind_notification_rule_id": [
      "aom_notification_rule",
      "1",
      "00********qq",
      "00*****3",
      "m***m"
    ],
    "event_source": [
      "CCE",
      "DCS",
      "ES",
      "AOM"
    ],
    "prom_instance_id": [
      "0",
      "796***7d-1**8-4**9-a**0-99*******ca0",
      "6cc***c8-f**f-4**4-9**2-90*******fcf",
      "90e***88-1**4-4**9-9**3-1f*******cd3"
    ],
    "resource_kind": [
      "HC:DCS:REDIS_3.0",
      "CCE",
      "HC:ES:METRICS",
      "AOM"
    ]
  }
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "AOM.02022500",
  "error_msg": "internal server error",
  "error_type": "INTERNAL_SERVER_ERROR",
  "trace_id": ""
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

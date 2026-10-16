# ListAlarmRuleTemplate

This API is used to query the alarm template list.

- Service: AOM (AOM)
- API Version: v2
- Request: `GET /v4/{{project_id}}/alarm-rules-template`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Enterprise-Project-Id
    optional    string    header    Enterprise project ID. For details, see [Obtaining an Enterprise Project ID](aom_04_0024.xml).
    - To query the instances in an enterprise project, enter the enterprise project ID.
    - To query the instances in all enterprise projects, enter **all_granted_eps**.
  --type
    required    string    query    Alarm template type. Default: **template**.
  --id
    optional    string    query    Alarm template ID.
```

## Examples

```bash
hcloud AOM ListAlarmRuleTemplate/v2 --cli-profile=profileName --project_id=value --type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  alarm_rule_templates.[N].alarm_rule_template_name
    string    Alarm template name.
  alarm_rule_templates.[N].alarm_rule_template_name_en
    string    Name of an alarm template.
  alarm_rule_templates.[N].alarm_rule_template_description
    string    Alarm template description.
  alarm_rule_templates.[N].alarm_rule_template_id
    string    Alarm template ID.
  alarm_rule_templates.[N].alarm_rule_template_project_id
    string    Project ID, which can be obtained from the console or by calling an API. For details, see [Obtaining a Project ID](aom_04_0024.xml).
  alarm_rule_templates.[N].alarm_rule_template_type
    string    Alarm template type.
    - statics: static alarm template.
    - dynamic: dynamic alarm template.
  alarm_rule_templates.[N].alarm_rule_template_source
    string    Source of an alarm template.
  alarm_rule_templates.[N].alarm_rule_template_binding.{*}
    string    Alarm rule bound to the alarm template.
  alarm_rule_templates.[N].alarm_template_spec_list.[N].related_cloud_service
    string    Associated cloud service.
  alarm_rule_templates.[N].alarm_template_spec_list.[N].related_cce_clusters.[N]
    array<string>    Associated CCE cluster.
  alarm_rule_templates.[N].alarm_template_spec_list.[N].related_prometheus_instances.[N]
    array<string>    Associated Prometheus instance.
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_notification.notification_type
    string    Notification type.
    - direct: direct alarm reporting
    - alarm_policy: alarm reporting after noise reduction
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_notification.route_group_enable
    boolean    Whether to enable the alarm grouping rule.
    - If the notification type is set to **alarm_policy**, set this parameter to **true**.
    - If the notification type is set to **direct**, set this parameter to **false**.
    If both **notify_triggered** and **notify_resolved** are set to **false**, **route_group_enable** must be set to **false**.
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_notification.route_group_rule
    string    Alarm grouping rule name.
    - If **route_group_enable** is set to **true**, enter an alarm grouping rule name.
    - If **route_group_enable** is set to **false**, enter **""**.
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_notification.notification_enable
    boolean    Whether to enable the alarm notification rule.
    - If the notification type is **direct**, set this parameter to **true**.
    - If the notification type is **alarm_policy**, set this parameter to **false**.
    If both **notify_triggered** and **notify_resolved** are set to **false**, **notification_enable** must be set to **false**.
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_notification.bind_notification_rule_id
    string    Alarm action rule ID.
    - If **notification_enable** is set to **true**, enter an alarm action rule ID.
    - If **notification_enable** is set to **false**, enter **""**.
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_notification.notify_resolved
    boolean    Whether to send a notification when an alarm is cleared.
    - true: Send a notification.
    - false: Do not send any notification.
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_notification.notify_triggered
    boolean    Whether to send a notification when an alarm is triggered.
    - true: Send a notification.
    - false: Do not send any notification.
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_notification.notify_frequency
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
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].alarm_template_name
    string    Name of an alarm rule in an alarm template.
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].alarm_template_name_en
    string    Name of an alarm rule in an alarm template.
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].desc
    string    Description of an alarm rule in an alarm template.
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].desc_en
    string    Description of an alarm rule in an alarm template.
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].alarm_template_spec_type
    string    Type of an alarm rule.
    - metric: metric alarm rule.
    - event: event alarm rule.
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].metric_alarm_template_spec.alarm_subtype
    string    Alarm rule type.
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].metric_alarm_template_spec.alarm_source
    string    Alarm source, for example, **CCE**.
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].metric_alarm_template_spec.monitor_type
    string    Monitoring type.
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].metric_alarm_template_spec.trigger_conditions.[N].metric_query_mode
    string    Metric query mode.
    - AOM: native AOM.
    - PROM: AOM Prometheus (metric query mode for a threshold alarm rule).
    - NATIVE_PROM: native Prometheus (metric query mode for a PromQL alarm rule).
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].metric_alarm_template_spec.trigger_conditions.[N].metric_namespace
    string    Metric namespace.
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].metric_alarm_template_spec.trigger_conditions.[N].metric_name
    string    Metric name.
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].metric_alarm_template_spec.trigger_conditions.[N].metric_unit
    string    Metric unit.
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].metric_alarm_template_spec.trigger_conditions.[N].metric_labels.[N]
    array<string>    Metric dimension.
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].metric_alarm_template_spec.trigger_conditions.[N].promql
    string    Prometheus statement.
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].metric_alarm_template_spec.trigger_conditions.[N].promql_expr
    string    Prometheus statement template.
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].metric_alarm_template_spec.trigger_conditions.[N].trigger_times
    integer    Number of consecutive periods.
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].metric_alarm_template_spec.trigger_conditions.[N].trigger_interval
    string    Check interval.
    - If **trigger_type** is set to **HOURLY***, set this parameter to **""**.
    - If **trigger_type** is set to **DAILY**, set 00:00–23:00. Example: 03:00.
    - If **trigger_type** is set to **WEEKLY**, select a day in a week and then select 00:00–23:00. Example: **1 03:00" indicates 03:00 on every Monday.
    - If **trigger_type** is set to **CRON**, specify a standard cron expression.
    - If **trigger_type** is set to **FIXED_RATE**, select 15s, 30s, 1–59 min, or 1–24 h.
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].metric_alarm_template_spec.trigger_conditions.[N].trigger_type
    string    Trigger frequency. Options:
    - FIXED_RATE: fixed interval.
    - HOURLY: every hour.
    - DAILY: every day.
    - WEEKLY: every week.
    - CRON: cron expression.
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].metric_alarm_template_spec.trigger_conditions.[N].promql_for
    string    Duration. Options:
    - 0: immediately.
    - 15s: 15 seconds.
    - 30s: 30 seconds.
    - 1m: 1 minute.
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].metric_alarm_template_spec.trigger_conditions.[N].aggregation_type
    string    Detection rule. Options:
    - average
    - minimum
    - maximum
    - sum
    - sampleCount
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].metric_alarm_template_spec.trigger_conditions.[N].operator
    string    Comparison operator. Options: **>**, **<**, **=**, **>=**, and **<=**.
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].metric_alarm_template_spec.trigger_conditions.[N].thresholds.{*}
    string    Key-value pair. The key indicates the alarm severity while the value indicates the alarm threshold.
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].metric_alarm_template_spec.trigger_conditions.[N].aggregation_window
    string    Statistical period. Options:
    - 15s: 15 seconds.
    - 30s: 30 seconds.
    - 1m: 1 minute.
    - 5m: 5 minutes.
    - 15m: 15 minutes.
    - 1h: 1 hour.
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].metric_alarm_template_spec.trigger_conditions.[N].cmdb.app_id
    string    Application ID.
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].metric_alarm_template_spec.trigger_conditions.[N].cmdb.node_ids.[N].node_type
    string    Node type.
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].metric_alarm_template_spec.trigger_conditions.[N].cmdb.node_ids.[N].node_id
    string    Node ID.
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].metric_alarm_template_spec.trigger_conditions.[N].query_match
    string    Query filter criteria.
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].metric_alarm_template_spec.trigger_conditions.[N].aom_monitor_level
    string    Monitoring layer.
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].metric_alarm_template_spec.trigger_conditions.[N].aggregate_type
    string    Aggregation mode.
    - by: not grouped
    - avg
    - max
    - min
    - sum
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].metric_alarm_template_spec.trigger_conditions.[N].metric_statistic_method
    string    Metric statistics method to be used when you set **Configuration Mode** to **Select from all metrics** during alarm rule setting.
    - single: single metric
    - mix: multi-metric combined operations
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].metric_alarm_template_spec.trigger_conditions.[N].expression
    string    Expression of a combined operation.
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].metric_alarm_template_spec.trigger_conditions.[N].mix_promql
    string    PromQL of a combined operation.
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].metric_alarm_template_spec.trigger_conditions.[N].alarm_message_template
    string    Notification content.
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].metric_alarm_template_spec.trigger_conditions.[N].promql_monitor_templates.[N]
    array<string>    Prometheus monitoring template. Default: **cluster**.
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].metric_alarm_template_spec.trigger_conditions.[N].query_param
    object    - For a PromQL alarm rule, set this parameter to **{\"defaultRule\":{\"label\":\"custom\",\"id\":\"custom\"},\"templateSelectd\":null,\"dimensionsList\":[]}**.
    - For a threshold alarm rule, leave this parameter blank.
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].metric_alarm_template_spec.no_data_conditions.[N].no_data_timeframe
    integer    Number of consecutive periods without data. Value range: 1–5. (If **notify_no_data** is set to **true**, this parameter is mandatory. If **notify_no_data** is set to **false**, leave this parameter blank.)
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].metric_alarm_template_spec.no_data_conditions.[N].no_data_alert_state
    string    Status of the threshold rule when the data is insufficient. (If **notify_no_data** is set to **true**, this parameter is mandatory. If **notify_no_data** is set to **false**, leave this parameter blank.)
    - no_data: A notification indicating insufficient data is sent.
    - alerting: An alarm is triggered.
    - ok: No exception occurs.
    - pre_state: Retain the previous state.
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].metric_alarm_template_spec.no_data_conditions.[N].notify_no_data
    boolean    Whether to take action when no data is reported. **true**: Enable the function. **false**: Disable the function.
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].metric_alarm_template_spec.alarm_tags.[N].auto_tags.[N]
    array<string>    Automatic tag.
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].metric_alarm_template_spec.alarm_tags.[N].custom_tags.[N]
    array<string>    Custom tag.
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].metric_alarm_template_spec.alarm_tags.[N].custom_annotations.[N]
    array<string>    Alarm annotation.
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].metric_alarm_template_spec.recovery_conditions.recovery_timeframe
    integer    Number of consecutive periods for which the trigger condition is not met to clear an alarm. Value range: 1–3. (If **recovery_timeframe** is specified, this parameter is mandatory.)
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].event_alarm_template_spec.alarm_subtype
    string    Alarm rule type.
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].event_alarm_template_spec.alarm_source
    string    Alarm source, for example, **CCE**.
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].event_alarm_template_spec.event_source
    string    Event source.
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].event_alarm_template_spec.monitor_object_templates.[N]
    array<string>    Monitored object template. Currently, only **clusterId** is supported.
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].event_alarm_template_spec.monitor_objects.[N].{*}
    string    Monitored object.
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].event_alarm_template_spec.trigger_conditions.[N].event_name
    string    Event name.
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].event_alarm_template_spec.trigger_conditions.[N].trigger_type
    string    Trigger mode.
    - immediately: An alarm is triggered immediately if the alarm condition is met.
    - accumulative: An alarm is triggered if the alarm condition is met for a specified number of times.
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].event_alarm_template_spec.trigger_conditions.[N].aggregation_window
    integer    Monitoring period. Unit: second. For example, **3600** indicates 1 hour. If **trigger_type** is set to **immediately**, leave this parameter blank. If **trigger_type** is set to **accumulative**, this parameter is mandatory.
    Value range:
    5 minutes, 20 minutes, 1 hour, 4 hours, or 24 hours.
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].event_alarm_template_spec.trigger_conditions.[N].operator
    string    Operator. Options: **>**, **<**, **=**, **>=**, and **<=**. If **trigger_type** is set to **immediately**, leave this parameter blank. If **trigger_type** is set to **accumulative**, this parameter is mandatory.
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].event_alarm_template_spec.trigger_conditions.[N].thresholds.{*}
    integer    Key-value pair. The key indicates the alarm severity while the value indicates the number of accumulated trigger times. If **trigger_type** is set to **immediately**, the value is **1**. If **trigger_type** is set to **accumulative**, the value ranges from 1 to 100. (This parameter is mandatory if **trigger_conditions** is specified.)
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].event_alarm_template_spec.trigger_conditions.[N].frequency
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
  alarm_rule_templates.[N].enterprise_project_id
    string    Enterprise project ID. For details, see [Obtaining an Enterprise Project ID](aom_04_0024.xml).
  alarm_rule_templates.[N].create_time
    integer    Creation time.
  alarm_rule_templates.[N].modify_time
    integer    Update time.
  alarm_rule_templates.[N].templating.list.[N].name
    string    Variable name.
  alarm_rule_templates.[N].templating.list.[N].type
    string    Variable type.
  alarm_rule_templates.[N].templating.list.[N].query
    string    Variable value.
  alarm_rule_templates.[N].templating.list.[N].description
    string    Variable description.
  alarm_rule_templates.[N].template_version
    string    Version of an alarm template.
  count
    integer    Total number of alarm templates.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "alarm_rule_templates": [
    {
      "alarm_rule_template_binding": {},
      "alarm_rule_template_id": "130****1802****3121",
      "alarm_rule_template_name": "aomTemplate",
      "alarm_rule_template_project_id": "2a47****cca5****8373****1bff****",
      "alarm_rule_template_type": "statics",
      "alarm_template_spec_list": [
        {
          "alarm_template_spec_items": [],
          "related_cce_clusters": [],
          "related_cloud_service": "VPC",
          "related_prometheus_instances": []
        }
      ],
      "create_time": 1732266984780,
      "enterprise_project_id": "0",
      "modify_time": 1732266984780
    }
  ],
  "count": 119
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# AddOrUpdateMetricOrEventAlarmRule

添加或修改AOM2.0指标类或事件类告警规则。

- 云服务：AOM（AOM）
- 接口版本：v2
- 请求方式：`POST /v4/{{project_id}}/alarm-rules`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Enterprise-Project-Id
    optional    string    header    企业项目id。获取方式请参见：[获取企业项目ID](aom_04_0024.xml) 。
    - 查询单个企业项目下实例，填写企业项目id。 
    - 查询所有企业项目下实例，填写“all_granted_eps”。
  --action_id
    required    string    query    告警规则id。
    - 新增告警时，填写"add-alarm-action"
    - 更新告警时，填写“update-alarm-action”
  --alarm_rule_name
    required    string    body    告警规则名称。
  --alarm_rule_type
    required    string    body    告警规则类型。
    - “metric”：指标告警规则
    - “event”：事件告警规则
  --alarm_notifications.bind_notification_rule_id
    optional    string    body    告警行动策略id。
    - 当notification_enable为true时，填告警行动策略id
    - 当notification_enable为false时，填“”
  --alarm_notifications.notification_enable
    optional    boolean    body    是否启用告警通知规则。
    - 当通知类型为“direct”时，填true
    - 当通知类型为“alarm_policy”时，填false
    如果告警触发“notify_triggered”或告警恢复“notify_resolved”都设置为false（即都不进行告警通知），则notification_enable需设置为false。
  --alarm_notifications.notification_type
    optional    string    body    通知类型。
    - “direct”：直接告警
    - “alarm_policy”：告警降噪
  --alarm_notifications.notify_frequency
    optional    integer    body    通知频率
    - 当通知类型为“alarm_policy”时，填“-1”
    - 当通知类型为“direct”时，
       - “0”：只告警一次
       - “300”：每5分钟
       - “600”：每10分钟
       - “900”：每15分钟
       - “1800”：每30分钟
       - “3600”：每1小时
       - “10800”：每3小时
       - “21600”：每6小时
       - “43200”：每12小时
       - “86400”：每天
  --alarm_notifications.notify_resolved
    optional    boolean    body    告警解决是否通知。
    - true：通知
    - false：不通知
  --alarm_notifications.notify_triggered
    optional    boolean    body    告警触发是否通知。
    - true：通知
    - false：不通知
  --alarm_notifications.route_group_enable
    optional    boolean    body    启用告警分组规则。
    - 当通知类型为“alarm_policy”时：true
    - 当通知类型为“direct”时：false
    如果告警触发“notify_triggered”或告警恢复“notify_resolved”都设置为false（即都不进行告警通知），则route_group_enable需设置为false。
  --alarm_notifications.route_group_rule
    optional    string    body    告警分组规则名称。
    - 当route_group_enable 为true时，填告警分组规则名称
    - 当route_group_enable 为false时，填“”
  --alarm_rule_description
    optional    string    body    告警规则描述。
  --alarm_rule_enable
    optional    boolean    body    是否启用。
  --alias
    optional    string    body    告警规则别名。最多可输入256个字符，只能包含中文、字母、数字、特殊字符（_-【】），开头、结尾不允许输入中划线、下划线。
  --event_alarm_spec.alarm_rule_template_bind_enable
    optional    boolean    body    是否绑定告警模板（废弃）。
  --event_alarm_spec.alarm_rule_template_id
    optional    string    body    告警模板id（废弃）。
  --event_alarm_spec.alarm_source
    optional    string    body    告警规则来源。
    - “systemEvent”：系统事件
    - “customEvent”：自定义事件
  --event_alarm_spec.event_source
    optional    string    body    告警来源。
    - “RDS”
    - “EVS”
    - “CCE”
    - “LTS”
    - “AOM”
  --event_alarm_spec.monitor_objects.[N].{*}
    optional    string    body    监控对象。
  --event_alarm_spec.trigger_conditions.[N].aggregation_window
    optional    integer    body    监控周期。单位为秒，例如 1小时 填“3600”，当trigger_type为“immediately”时 该参数为空，当trigger_type为“accumulative”时 该参数必填。
    监控周期范围：
    5分钟，20分钟，1小时，4小时，24小时。
  --event_alarm_spec.trigger_conditions.[N].event_name
    optional    string    body    事件名称。
  --event_alarm_spec.trigger_conditions.[N].frequency
    optional    string    body    事件类告警频率。当trigger_type为“immediately”时 值为-1。
    - “-1”：N/A
    - “0”：只告警一次
    - “300”：每5分钟
    - “600”：每10分钟：
    - “900”：每15分钟：
    - “1800”：每30分钟：
    - “3600”：每1小时：
    - “10800”：每3小时：
    - “21600”：每6小时：
    - “43200”：每12小时：
    - “86400”：每天：
  --event_alarm_spec.trigger_conditions.[N].operator
    optional    string    body    判断条件：“>”,“<”,“=”,“>=”,“<=”，当trigger_type为“immediately”时 该参数为空。当trigger_type为“accumulative”时 该参数必填。
  --event_alarm_spec.trigger_conditions.[N].thresholds.{*}
    optional    integer    body    键值对形式，键为告警级别，值为累计次数，当trigger_type为“immediately”时 累计次数为1。当当trigger_type为“accumulative”时 累计次数范围为1~100 （如果trigger_conditions参数不为空，该参数必填）
  --event_alarm_spec.trigger_conditions.[N].trigger_type
    optional    string    body    触发方式：
    - “immediately”：立即触发
    - “accumulative”：累计触发
  --metric_alarm_spec.alarm_rule_template_bind_enable
    optional    boolean    body    是否绑定告警规则模版（废弃）。
  --metric_alarm_spec.alarm_rule_template_id
    optional    string    body    告警规则模版id（废弃）。
  --metric_alarm_spec.alarm_tags.[N].auto_tags.[N]
    optional    array<string>    body    自动标签。
  --metric_alarm_spec.alarm_tags.[N].custom_annotations.[N]
    optional    array<string>    body    告警标注。
  --metric_alarm_spec.alarm_tags.[N].custom_tags.[N]
    optional    array<string>    body    自定义标签。
  --metric_alarm_spec.monitor_objects.[N].{*}
    optional    string    body    监控对象。
  --metric_alarm_spec.monitor_type
    optional    string    body    监控类型。
    - “all_metric”：全量指标
    - “promql”：PromQL
    - “resource”：（日落）资源类型
  --metric_alarm_spec.no_data_conditions.[N].no_data_alert_state
    optional    string    body    数据不足时，阈值规则的状态。（当"notify_no_data"为true时，该参数必填，当"notify_no_data"为false时，该参数为空）
    - “no_data”：数据不足并发送通知
    - “alerting”：告警
    - “ok”：正常
    - “pre_state”：保持上一个状态
  --metric_alarm_spec.no_data_conditions.[N].no_data_timeframe
    optional    integer    body    无数据处理连续周期。取值范围为1~5。（当"notify_no_data"为true时，该参数必填，当"notify_no_data"为false时，该参数为空）
  --metric_alarm_spec.no_data_conditions.[N].notify_no_data
    optional    boolean    body    无数据处理开关。true表示启用无数据处理，false表示关闭无数据处理。
  --metric_alarm_spec.recovery_conditions.recovery_timeframe
    optional    integer    body    告警恢复周期的个数。取值范围为1~3 (如果recovery_timeframe 参数不为空，该参数必填）
  --metric_alarm_spec.trigger_conditions.[N].aggregate_type
    optional    string    body    聚合方式。
    - “by”：不分组
    - “avg”
    - “max”
    - “min”
    - “sum”
  --metric_alarm_spec.trigger_conditions.[N].aggregation_type
    optional    string    body    统计方式：
    - average
    - minimum
    - maximum
    - sum
    - sampleCount
  --metric_alarm_spec.trigger_conditions.[N].aggregation_window
    optional    string    body    统计周期。
    - “15s”
    - “30s”
    - “1m”
    - “5m”
    - “15m”
    - “1h”
  --metric_alarm_spec.trigger_conditions.[N].aom_monitor_level
    optional    string    body    监控层级。
  --metric_alarm_spec.trigger_conditions.[N].cmdb.app_id
    optional    string    body    应用id。
  --metric_alarm_spec.trigger_conditions.[N].cmdb.node_ids.[N].node_id
    optional    string    body    节点id。
  --metric_alarm_spec.trigger_conditions.[N].cmdb.node_ids.[N].node_type
    optional    string    body    节点类型。
  --metric_alarm_spec.trigger_conditions.[N].expression
    optional    string    body    混合运算的表达式。
  --metric_alarm_spec.trigger_conditions.[N].metric_labels.[N]
    optional    array<string>    body    指标维度。
  --metric_alarm_spec.trigger_conditions.[N].metric_name
    optional    string    body    指标名称。
  --metric_alarm_spec.trigger_conditions.[N].metric_namespace
    optional    string    body    指标命名空间。
  --metric_alarm_spec.trigger_conditions.[N].metric_query_mode
    optional    string    body    指标查询模式。
    - “AOM”：AOM原生
    - “PROM”：AOM Prometheus
    - “NATIVE_PROM”：原生Prometheus
  --metric_alarm_spec.trigger_conditions.[N].metric_statistic_method
    optional    string    body    当配置方式为全量指标时可选择的指标运算方式。
    - “single”：单个指标进行运算
    - “mix”：多个指标进行混合运算
  --metric_alarm_spec.trigger_conditions.[N].metric_unit
    optional    string    body    指标单位。
  --metric_alarm_spec.trigger_conditions.[N].mix_promql
    optional    string    body    混合运算的promQL。
  --metric_alarm_spec.trigger_conditions.[N].operator
    optional    string    body    判断条件：“>”,“<”,“=”,“>=”,“<=”
  --metric_alarm_spec.trigger_conditions.[N].promql
    optional    string    body    Prometheus语句。
  --metric_alarm_spec.trigger_conditions.[N].promql_expr
    optional    string    body    Prometheus语句模板。
  --metric_alarm_spec.trigger_conditions.[N].promql_for
    optional    string    body    Prometheus原生监控时长。
  --metric_alarm_spec.trigger_conditions.[N].query_match
    optional    string    body    查询筛选条件。
  --metric_alarm_spec.trigger_conditions.[N].query_param
    optional    object    body    查询参数
  --metric_alarm_spec.trigger_conditions.[N].thresholds.{*}
    optional    string    body    键值对形式，键为告警级别，值为告警阈值
  --metric_alarm_spec.trigger_conditions.[N].trigger_interval
    optional    string    body    检查频率周期。
    - 当trigger_type 为“HOURLY”时，填“”
    - 当trigger_type为“DAILY”时，格式为：“小时” 例如 每天凌晨三点"03:00"
    - 当trigger_type为“WEEKLY”时，格式为：“星期 小时”例如每周一凌晨三点 “1 03:00”
    - 当trigger_type为“CRON”时，格式为 标准CRON表达式
    - 当trigger_type为“FIXED_RATE”时，秒的取值为15s，30s，分钟为 1~59，小时为 1~24。例如：“15s”，“30s”，“1min”，“1h”
  --metric_alarm_spec.trigger_conditions.[N].trigger_times
    optional    integer    body    连续周期个数。
  --metric_alarm_spec.trigger_conditions.[N].trigger_type
    optional    string    body    触发频率的类型：
    - “FIXED_RATE”：固定间隔
    - “HOURLY”：每小时
    - “DAILY”：每天
    - “WEEKLY”：每周
    - “CRON”：Cron表达式
  --prom_instance_id
    optional    string    body    Prometheus实例id。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AOM AddOrUpdateMetricOrEventAlarmRule/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AOM AddOrUpdateMetricOrEventAlarmRule/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AOM AddOrUpdateMetricOrEventAlarmRule/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error_code
    string    错误码。
  error_message
    string    错误信息。
  alarm_rules.[N].alarm_rule_name
    string    告警规则名称。
  alarm_rules.[N].result
    string    告警规则新增或修改结果。
```

## 输出示例

### 成功响应示例（HTTP 200）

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
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AOM.02021006",
  "error_msg": "This rule actionId is invalid",
  "error_type": "PARAM_INVALID",
  "trace_id": "58ef0f7c107a2b577f78b9cc7f48b46f"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "AOM.02021500",
  "error_msg": "internal server error",
  "error_type": "INTERNAL_SERVER_ERROR",
  "trace_id": ""
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

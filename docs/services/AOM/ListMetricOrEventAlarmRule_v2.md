# ListMetricOrEventAlarmRule

查询AOM2.0指标类或者事件类告警规则列表。

- 云服务：AOM（AOM）
- 接口版本：v2
- 请求方式：`GET /v4/{{project_id}}/alarm-rules`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Enterprise-Project-Id
    optional    string    header    企业项目id。获取方式请参见：[获取企业项目ID](aom_04_0024.xml)。
    - 查询单个企业项目下实例，填写企业项目id。 
    - 查询所有企业项目下实例，填写“all_granted_eps”。
  --alarm_rule_status
    optional    string    query    告警规则状态。
    - “OK”：正常
    - “alarm”：超限阈值
    - “Effective”：生效中
    - “Invalid”：停用中
  --alarm_rule_type
    optional    string    query    告警规则类型。
    - “metric”：指标告警规则
    - “event”：事件告警规则
  --bind_notification_rule_id
    optional    string    query    绑定的告警行动规则名称。
  --event_severity
    optional    string    query    事件告警级别。
    - “Critical"
    - “Major”
    - “Minor”
    - “Info”
  --event_source
    optional    string    query    事件告警规则事件来源。
    - “RDS”
    - “EVS”
    - “CCE”
    - “LTS”
    - “AOM”
  --limit
    optional    string    query    用于限制本次返回的结果数据条数。
  --name
    optional    string    query    告警规则名称。
  --offset
    optional    string    query    分页查询起始位置，为非负整数。
  --prom_instance_id
    optional    string    query    Prometheus实例id。
  --related_cce_clusters
    optional    string    query    CCE集群id。
  --sort_by
    optional    string    query    根据告警规则名称或者告警创建时间排序。
    - alarm_rule_name.asc
    - alarm_create_time.desc
```

## 请求示例

1. 执行 `hcloud AOM ListMetricOrEventAlarmRule/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AOM ListMetricOrEventAlarmRule/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

```bash
hcloud AOM ListMetricOrEventAlarmRule/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  alarm_rules.[N].alarm_create_time
    integer    告警规则创建时间。
  alarm_rules.[N].alarm_update_time
    integer    告警规则修改时间。
  alarm_rules.[N].alarm_rule_name
    string    告警规则名称。
  alarm_rules.[N].alarm_rule_id
    integer    告警规则id。
  alarm_rules.[N].enterprise_project_id
    string    企业项目id。
  alarm_rules.[N].prom_instance_id
    string    Prometheus实例id。
  alarm_rules.[N].alarm_rule_description
    string    告警规则描述。
  alarm_rules.[N].alarm_rule_enable
    boolean    是否启用。
  alarm_rules.[N].alarm_rule_status
    string    告警状态。
    - “OK”：正常
    - “alarm”：超限阈值
    - “Effective”：生效中
    - “Invalid”：停用中
  alarm_rules.[N].alarm_rule_type
    string    规则类型。
    - “metric”：指标告警规则
    - “event”：事件告警规则
  alarm_rules.[N].metric_alarm_spec.monitor_type
    string    监控类型。
    - “all_metric”：全量指标
    - “promql”：PromQL
    - “resource”：（日落）资源类型
  alarm_rules.[N].metric_alarm_spec.no_data_conditions.[N].no_data_timeframe
    integer    无数据处理连续周期。取值范围为1~5。（当"notify_no_data"为true时，该参数必填，当"notify_no_data"为false时，该参数为空）
  alarm_rules.[N].metric_alarm_spec.no_data_conditions.[N].no_data_alert_state
    string    数据不足时，阈值规则的状态。（当"notify_no_data"为true时，该参数必填，当"notify_no_data"为false时，该参数为空）
    - “no_data”：数据不足并发送通知
    - “alerting”：告警
    - “ok”：正常
    - “pre_state”：保持上一个状态
  alarm_rules.[N].metric_alarm_spec.no_data_conditions.[N].notify_no_data
    boolean    无数据处理开关。true表示启用无数据处理，false表示关闭无数据处理。
  alarm_rules.[N].metric_alarm_spec.alarm_tags.[N].auto_tags.[N]
    array<string>    自动标签。
  alarm_rules.[N].metric_alarm_spec.alarm_tags.[N].custom_tags.[N]
    array<string>    自定义标签。
  alarm_rules.[N].metric_alarm_spec.alarm_tags.[N].custom_annotations.[N]
    array<string>    告警标注。
  alarm_rules.[N].metric_alarm_spec.monitor_objects.[N].{*}
    string    监控对象。
  alarm_rules.[N].metric_alarm_spec.recovery_conditions.recovery_timeframe
    integer    告警恢复周期的个数。取值范围为1~3 (如果recovery_timeframe 参数不为空，该参数必填）
  alarm_rules.[N].metric_alarm_spec.trigger_conditions.[N].metric_query_mode
    string    指标查询模式。
    - “AOM”：AOM原生
    - “PROM”：AOM Prometheus
    - “NATIVE_PROM”：原生Prometheus
  alarm_rules.[N].metric_alarm_spec.trigger_conditions.[N].metric_namespace
    string    指标命名空间。
  alarm_rules.[N].metric_alarm_spec.trigger_conditions.[N].metric_name
    string    指标名称。
  alarm_rules.[N].metric_alarm_spec.trigger_conditions.[N].metric_unit
    string    指标单位。
  alarm_rules.[N].metric_alarm_spec.trigger_conditions.[N].metric_labels.[N]
    array<string>    指标维度。
  alarm_rules.[N].metric_alarm_spec.trigger_conditions.[N].promql
    string    Prometheus语句。
  alarm_rules.[N].metric_alarm_spec.trigger_conditions.[N].promql_expr
    string    Prometheus语句模板。
  alarm_rules.[N].metric_alarm_spec.trigger_conditions.[N].trigger_times
    integer    连续周期个数。
  alarm_rules.[N].metric_alarm_spec.trigger_conditions.[N].trigger_interval
    string    检查频率周期。
    - 当trigger_type 为“HOURLY”时，填“”
    - 当trigger_type为“DAILY”时，格式为：“小时” 例如 每天凌晨三点"03:00"
    - 当trigger_type为“WEEKLY”时，格式为：“星期 小时”例如每周一凌晨三点 “1 03:00”
    - 当trigger_type为“CRON”时，格式为 标准CRON表达式
    - 当trigger_type为“FIXED_RATE”时，秒的取值为15s，30s，分钟为 1~59，小时为 1~24。例如：“15s”，“30s”，“1min”，“1h”
  alarm_rules.[N].metric_alarm_spec.trigger_conditions.[N].trigger_type
    string    触发频率的类型：
    - “FIXED_RATE”：固定间隔
    - “HOURLY”：每小时
    - “DAILY”：每天
    - “WEEKLY”：每周
    - “CRON”：Cron表达式
  alarm_rules.[N].metric_alarm_spec.trigger_conditions.[N].promql_for
    string    Prometheus原生监控时长。
  alarm_rules.[N].metric_alarm_spec.trigger_conditions.[N].aggregation_type
    string    统计方式：
    - average
    - minimum
    - maximum
    - sum
    - sampleCount
  alarm_rules.[N].metric_alarm_spec.trigger_conditions.[N].operator
    string    判断条件：“>”,“<”,“=”,“>=”,“<=”
  alarm_rules.[N].metric_alarm_spec.trigger_conditions.[N].thresholds.{*}
    string    键值对形式，键为告警级别，值为告警阈值
  alarm_rules.[N].metric_alarm_spec.trigger_conditions.[N].aggregation_window
    string    统计周期。
    - “15s”
    - “30s”
    - “1m”
    - “5m”
    - “15m”
    - “1h”
  alarm_rules.[N].metric_alarm_spec.trigger_conditions.[N].cmdb.app_id
    string    应用id。
  alarm_rules.[N].metric_alarm_spec.trigger_conditions.[N].cmdb.node_ids.[N].node_type
    string    节点类型。
  alarm_rules.[N].metric_alarm_spec.trigger_conditions.[N].cmdb.node_ids.[N].node_id
    string    节点id。
  alarm_rules.[N].metric_alarm_spec.trigger_conditions.[N].query_match
    string    查询筛选条件。
  alarm_rules.[N].metric_alarm_spec.trigger_conditions.[N].query_param
    object    查询参数
  alarm_rules.[N].metric_alarm_spec.trigger_conditions.[N].aom_monitor_level
    string    监控层级。
  alarm_rules.[N].metric_alarm_spec.trigger_conditions.[N].aggregate_type
    string    聚合方式。
    - “by”：不分组
    - “avg”
    - “max”
    - “min”
    - “sum”
  alarm_rules.[N].metric_alarm_spec.trigger_conditions.[N].metric_statistic_method
    string    当配置方式为全量指标时可选择的指标运算方式。
    - “single”：单个指标进行运算
    - “mix”：多个指标进行混合运算
  alarm_rules.[N].metric_alarm_spec.trigger_conditions.[N].expression
    string    混合运算的表达式。
  alarm_rules.[N].metric_alarm_spec.trigger_conditions.[N].mix_promql
    string    混合运算的promQL。
  alarm_rules.[N].metric_alarm_spec.alarm_rule_template_bind_enable
    boolean    是否绑定告警规则模版（废弃）。
  alarm_rules.[N].metric_alarm_spec.alarm_rule_template_id
    string    告警规则模版id（废弃）。
  alarm_rules.[N].event_alarm_spec.alarm_source
    string    告警规则来源。
    - “systemEvent”：系统事件
    - “customEvent”：自定义事件
  alarm_rules.[N].event_alarm_spec.event_source
    string    告警来源。
    - “RDS”
    - “EVS”
    - “CCE”
    - “LTS”
    - “AOM”
  alarm_rules.[N].event_alarm_spec.monitor_objects.[N].{*}
    string    监控对象。
  alarm_rules.[N].event_alarm_spec.trigger_conditions.[N].event_name
    string    事件名称。
  alarm_rules.[N].event_alarm_spec.trigger_conditions.[N].trigger_type
    string    触发方式：
    - “immediately”：立即触发
    - “accumulative”：累计触发
  alarm_rules.[N].event_alarm_spec.trigger_conditions.[N].aggregation_window
    integer    监控周期。单位为秒，例如 1小时 填“3600”，当trigger_type为“immediately”时 该参数为空，当trigger_type为“accumulative”时 该参数必填。
    监控周期范围：
    5分钟，20分钟，1小时，4小时，24小时。
  alarm_rules.[N].event_alarm_spec.trigger_conditions.[N].operator
    string    判断条件：“>”,“<”,“=”,“>=”,“<=”，当trigger_type为“immediately”时 该参数为空。当trigger_type为“accumulative”时 该参数必填。
  alarm_rules.[N].event_alarm_spec.trigger_conditions.[N].thresholds.{*}
    integer    键值对形式，键为告警级别，值为累计次数，当trigger_type为“immediately”时 累计次数为1。当当trigger_type为“accumulative”时 累计次数范围为1~100 （如果trigger_conditions参数不为空，该参数必填）
  alarm_rules.[N].event_alarm_spec.trigger_conditions.[N].frequency
    string    事件类告警频率。当trigger_type为“immediately”时 值为-1。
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
  alarm_rules.[N].event_alarm_spec.alarm_rule_template_bind_enable
    boolean    是否绑定告警模板（废弃）。
  alarm_rules.[N].event_alarm_spec.alarm_rule_template_id
    string    告警模板id（废弃）。
  alarm_rules.[N].alarm_notifications.notification_type
    string    通知类型。
    - “direct”：直接告警
    - “alarm_policy”：告警降噪
  alarm_rules.[N].alarm_notifications.route_group_enable
    boolean    启用告警分组规则。
    - 当通知类型为“alarm_policy”时：true
    - 当通知类型为“direct”时：false
    如果告警触发“notify_triggered”或告警恢复“notify_resolved”都设置为false（即都不进行告警通知），则route_group_enable需设置为false。
  alarm_rules.[N].alarm_notifications.route_group_rule
    string    告警分组规则名称。
    - 当route_group_enable 为true时，填告警分组规则名称
    - 当route_group_enable 为false时，填“”
  alarm_rules.[N].alarm_notifications.notification_enable
    boolean    是否启用告警通知规则。
    - 当通知类型为“direct”时，填true
    - 当通知类型为“alarm_policy”时，填false
    如果告警触发“notify_triggered”或告警恢复“notify_resolved”都设置为false（即都不进行告警通知），则notification_enable需设置为false。
  alarm_rules.[N].alarm_notifications.bind_notification_rule_id
    string    告警行动策略id。
    - 当notification_enable为true时，填告警行动策略id
    - 当notification_enable为false时，填“”
  alarm_rules.[N].alarm_notifications.notify_resolved
    boolean    告警解决是否通知。
    - true：通知
    - false：不通知
  alarm_rules.[N].alarm_notifications.notify_triggered
    boolean    告警触发是否通知。
    - true：通知
    - false：不通知
  alarm_rules.[N].alarm_notifications.notify_frequency
    integer    通知频率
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
  alarm_rules.[N].user_id
    string    用户id。
  metadata
    object    元数据信息。
  count
    integer    告警规则数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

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
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "AOM.02022500",
  "error_msg": "internal server error",
  "error_type": "INTERNAL_SERVER_ERROR",
  "trace_id": ""
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

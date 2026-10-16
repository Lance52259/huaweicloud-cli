# ListAlarmRuleTemplate

该接口用于查询告警模板列表。

- 云服务：AOM（AOM）
- 接口版本：v2
- 请求方式：`GET /v4/{{project_id}}/alarm-rules-template`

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
  --type
    required    string    query    告警模板类型。默认值为“template”
  --id
    optional    string    query    告警模板id。
```

## 请求示例

```bash
hcloud AOM ListAlarmRuleTemplate/v2 --cli-profile=profileName --project_id=value --type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  alarm_rule_templates.[N].alarm_rule_template_name
    string    告警模板名称。
  alarm_rule_templates.[N].alarm_rule_template_name_en
    string    告警模板英文名称。
  alarm_rule_templates.[N].alarm_rule_template_description
    string    告警模板描述。
  alarm_rule_templates.[N].alarm_rule_template_id
    string    告警模板id。
  alarm_rule_templates.[N].alarm_rule_template_project_id
    string    项目ID，可以从控制台获取，也可以从调用API处获取。获取方式请参见：[获取项目ID](aom_04_0024.xml)。
  alarm_rule_templates.[N].alarm_rule_template_type
    string    告警模板类型
    - “statics”：静态告警模板
    - “dynamic”：动态告警模板
  alarm_rule_templates.[N].alarm_rule_template_source
    string    告警模板来源。
  alarm_rule_templates.[N].alarm_rule_template_binding.{*}
    string    告警模板所绑定的告警规则。
  alarm_rule_templates.[N].alarm_template_spec_list.[N].related_cloud_service
    string    关联的云服务。
  alarm_rule_templates.[N].alarm_template_spec_list.[N].related_cce_clusters.[N]
    array<string>    关联的CCE集群。
  alarm_rule_templates.[N].alarm_template_spec_list.[N].related_prometheus_instances.[N]
    array<string>    关联的Prom实例。
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_notification.notification_type
    string    通知类型。
    - “direct”：直接告警
    - “alarm_policy”：告警降噪
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_notification.route_group_enable
    boolean    启用告警分组规则。
    - 当通知类型为“alarm_policy”时：true
    - 当通知类型为“direct”时：false
    如果告警触发“notify_triggered”或告警恢复“notify_resolved”都设置为false（即都不进行告警通知），则route_group_enable需设置为false。
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_notification.route_group_rule
    string    告警分组规则名称。
    - 当route_group_enable 为true时，填告警分组规则名称
    - 当route_group_enable 为false时，填“”
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_notification.notification_enable
    boolean    是否启用告警通知规则。
    - 当通知类型为“direct”时，填true
    - 当通知类型为“alarm_policy”时，填false
    如果告警触发“notify_triggered”或告警恢复“notify_resolved”都设置为false（即都不进行告警通知），则notification_enable需设置为false。
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_notification.bind_notification_rule_id
    string    告警行动策略id。
    - 当notification_enable为true时，填告警行动策略id
    - 当notification_enable为false时，填“”
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_notification.notify_resolved
    boolean    告警解决是否通知。
    - true：通知
    - false：不通知
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_notification.notify_triggered
    boolean    告警触发是否通知。
    - true：通知
    - false：不通知
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_notification.notify_frequency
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
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].alarm_template_name
    string    告警模板下单个告警规则名称。
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].alarm_template_name_en
    string    告警模板下单个告警规则英文名称。
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].desc
    string    告警模板下单个告警规则描述。
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].desc_en
    string    告警模板下单个告警规则英文描述。
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].alarm_template_spec_type
    string    告警模板下单个告警规则类型。
    “metric”：指标告警
    “event”：事件告警
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].metric_alarm_template_spec.alarm_subtype
    string    告警规则类别。
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].metric_alarm_template_spec.alarm_source
    string    告警规则来源云服务：CCE 创建标识。
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].metric_alarm_template_spec.monitor_type
    string    监控类型。
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].metric_alarm_template_spec.trigger_conditions.[N].metric_query_mode
    string    指标查询模式。
    - “AOM”：AOM原生
    - “PROM”：AOM Prometheus
    - “NATIVE_PROM”：原生Prometheus
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].metric_alarm_template_spec.trigger_conditions.[N].metric_namespace
    string    指标命名空间。
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].metric_alarm_template_spec.trigger_conditions.[N].metric_name
    string    指标名称。
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].metric_alarm_template_spec.trigger_conditions.[N].metric_unit
    string    指标单位。
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].metric_alarm_template_spec.trigger_conditions.[N].metric_labels.[N]
    array<string>    指标维度。
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].metric_alarm_template_spec.trigger_conditions.[N].promql
    string    Prometheus语句。
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].metric_alarm_template_spec.trigger_conditions.[N].promql_expr
    string    Prometheus语句模板。
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].metric_alarm_template_spec.trigger_conditions.[N].trigger_times
    integer    连续周期个数。
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].metric_alarm_template_spec.trigger_conditions.[N].trigger_interval
    string    检查频率周期。
    - 当trigger_type 为“HOURLY”时，填“”
    - 当trigger_type为“DAILY”时，格式为：“小时” 。例如每天凌晨三点"03:00"。
    - 当trigger_type为“WEEKLY”时，格式为：“星期 小时”。例如每周一凌晨三点 “1 03:00”。
    - 当trigger_type为“CRON”时，格式为标准CRON表达式。
    - 当trigger_type为“FIXED_RATE”时，秒的取值为15s，30s，分钟为 1~59，小时为 1~24。例如“15s”，“30s”，“1min”，“1h”。
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].metric_alarm_template_spec.trigger_conditions.[N].trigger_type
    string    触发频率的类型：
    - “FIXED_RATE”：固定间隔
    - “HOURLY”：每小时
    - “DAILY”：每天
    - “WEEKLY”：每周
    - “CRON”：Cron表达式
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].metric_alarm_template_spec.trigger_conditions.[N].promql_for
    string    持续时间。
    持续时间范围：
    - “0”：立即
    - “15s”：15秒
    - “30s”：30秒
    - “1m”：1分钟
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].metric_alarm_template_spec.trigger_conditions.[N].aggregation_type
    string    检测规则：
    - average：平均值
    - minimum：最小值
    - maximum：最大值
    - sum：总计
    - sampleCount：样本
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].metric_alarm_template_spec.trigger_conditions.[N].operator
    string    判断条件：“>”,“<”,“=”,“>=”,“<=”
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].metric_alarm_template_spec.trigger_conditions.[N].thresholds.{*}
    string    键值对形式，键为告警级别，值为告警阈值
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].metric_alarm_template_spec.trigger_conditions.[N].aggregation_window
    string    统计周期。
    - “15s”：15秒
    - “30s”：30秒
    - “1m”：1分钟
    - “5m”：5分钟
    - “15m”：15分钟
    - “1h”：1小时
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].metric_alarm_template_spec.trigger_conditions.[N].cmdb.app_id
    string    应用id。
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].metric_alarm_template_spec.trigger_conditions.[N].cmdb.node_ids.[N].node_type
    string    节点类型。
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].metric_alarm_template_spec.trigger_conditions.[N].cmdb.node_ids.[N].node_id
    string    节点id。
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].metric_alarm_template_spec.trigger_conditions.[N].query_match
    string    查询筛选条件。
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].metric_alarm_template_spec.trigger_conditions.[N].aom_monitor_level
    string    监控层级。
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].metric_alarm_template_spec.trigger_conditions.[N].aggregate_type
    string    聚合方式。
    - “by”：不分组
    - “avg”
    - “max”
    - “min”
    - “sum”
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].metric_alarm_template_spec.trigger_conditions.[N].metric_statistic_method
    string    当配置方式为全量指标时可选择的指标运算方式。
    - “single”：单个指标进行运算
    - “mix”：多个指标进行混合运算
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].metric_alarm_template_spec.trigger_conditions.[N].expression
    string    混合运算的表达式。
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].metric_alarm_template_spec.trigger_conditions.[N].mix_promql
    string    混合运算的promQL。
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].metric_alarm_template_spec.trigger_conditions.[N].alarm_message_template
    string    通知内容。
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].metric_alarm_template_spec.trigger_conditions.[N].promql_monitor_templates.[N]
    array<string>    Prometheus监控模板。默认为cluster。
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].metric_alarm_template_spec.trigger_conditions.[N].query_param
    object    - PromQL告警规则，该参数为"{\"defaultRule\":{\"label\":\"自定义\",\"id\":\"custom\"},\"templateSelectd\":null,\"dimensionsList\":[]}"
    - 阈值告警规则，该参数为空。
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].metric_alarm_template_spec.no_data_conditions.[N].no_data_timeframe
    integer    无数据处理连续周期。取值范围为1~5。（当"notify_no_data"为true时，该参数必填，当"notify_no_data"为false时，该参数为空）
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].metric_alarm_template_spec.no_data_conditions.[N].no_data_alert_state
    string    数据不足时，阈值规则的状态。（当"notify_no_data"为true时，该参数必填，当"notify_no_data"为false时，该参数为空）
    - “no_data”：数据不足并发送通知
    - “alerting”：告警
    - “ok”：正常
    - “pre_state”：保持上一个状态
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].metric_alarm_template_spec.no_data_conditions.[N].notify_no_data
    boolean    无数据处理开关。true表示启用无数据处理，false表示关闭无数据处理。
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].metric_alarm_template_spec.alarm_tags.[N].auto_tags.[N]
    array<string>    自动标签。
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].metric_alarm_template_spec.alarm_tags.[N].custom_tags.[N]
    array<string>    自定义标签。
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].metric_alarm_template_spec.alarm_tags.[N].custom_annotations.[N]
    array<string>    告警标注。
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].metric_alarm_template_spec.recovery_conditions.recovery_timeframe
    integer    告警恢复周期的个数。取值范围为1~3 (如果recovery_timeframe 参数不为空，该参数必填）
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].event_alarm_template_spec.alarm_subtype
    string    告警规则类别。
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].event_alarm_template_spec.alarm_source
    string    告警规则来源云服务：CCE 创建标识。
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].event_alarm_template_spec.event_source
    string    告警来源。
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].event_alarm_template_spec.monitor_object_templates.[N]
    array<string>    监控对象模板（创建告警时需要补齐里面的内容）。
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].event_alarm_template_spec.monitor_objects.[N].{*}
    string    监控对象。
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].event_alarm_template_spec.trigger_conditions.[N].event_name
    string    事件名称。
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].event_alarm_template_spec.trigger_conditions.[N].trigger_type
    string    触发方式：
    - “immediately”：立即触发
    - “accumulative”：累计触发
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].event_alarm_template_spec.trigger_conditions.[N].aggregation_window
    integer    监控周期。单位为秒，例如 1小时 填“3600”，当trigger_type为“immediately”时 该参数为空，当trigger_type为“accumulative”时 该参数必填。
    监控周期范围：
    5分钟，20分钟，1小时，4小时，24小时。
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].event_alarm_template_spec.trigger_conditions.[N].operator
    string    判断条件：“>”,“<”,“=”,“>=”,“<=”，当trigger_type为“immediately”时 该参数为空。当trigger_type为“accumulative”时 该参数必填。
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].event_alarm_template_spec.trigger_conditions.[N].thresholds.{*}
    integer    键值对形式，键为告警级别，值为累计次数，当trigger_type为“immediately”时 累计次数为1。当当trigger_type为“accumulative”时 累计次数范围为1~100 （如果trigger_conditions参数不为空，该参数必填）
  alarm_rule_templates.[N].alarm_template_spec_list.[N].alarm_template_spec_items.[N].event_alarm_template_spec.trigger_conditions.[N].frequency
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
  alarm_rule_templates.[N].enterprise_project_id
    string    企业项目id。获取方式请参见：[获取企业项目ID](aom_04_0024.xml)。
  alarm_rule_templates.[N].create_time
    integer    创建时间。
  alarm_rule_templates.[N].modify_time
    integer    更新时间。
  alarm_rule_templates.[N].templating.list.[N].name
    string    变量名称。
  alarm_rule_templates.[N].templating.list.[N].type
    string    变量类型。
  alarm_rule_templates.[N].templating.list.[N].query
    string    变量值。
  alarm_rule_templates.[N].templating.list.[N].description
    string    变量描述。
  alarm_rule_templates.[N].template_version
    string    告警模板版本。
  count
    integer    告警模板总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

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

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

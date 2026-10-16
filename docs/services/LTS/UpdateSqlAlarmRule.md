# UpdateSqlAlarmRule

该接口用于修改SQL告警

- 云服务：LTS（LTS）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/lts/alarms/sql-alarm-rule`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --condition_expression
    required    string    body    条件表达式
  --domain_id
    required    string    body    domainId
  --frequency.type
    required    string    body    时间类型。
  --notification_frequency
    required    integer    body    通知频率,单位(分钟)
  --sql_alarm_level
    required    string    body    告警级别
  --sql_alarm_rule_id
    required    string    body    SQL告警id
  --sql_alarm_rule_name
    required    string    body    SQL告警名称
  --sql_requests.[N].log_group_id
    required    string    body    日志组id
  --sql_requests.[N].log_stream_id
    required    string    body    日志流id
  --sql_requests.[N].sql
    required    string    body    sql语句
  --alarm_action_rule_name
    optional    string    body    告警行动规则名称
    >alarm_action_rule_name和notification_save_rule可以选填一个，如果都填，优先选择alarm_action_rule_name
  --alarm_rule_alias
    optional    string    body    规则名称
  --enterprise_project_id
    optional    string    body    **参数解释：**
    企业项目id信息。
    **约束限制：**
    不涉及。
  --frequency.cron_expr
    optional    string    body    当字段type为"CRON"时取该字段。
  --frequency.day_of_week
    optional    integer    body    当字段type为"WEEKLY"时取该字段（周日~周六）。
  --frequency.fixed_rate
    optional    integer    body    当字段type为"FIXED_RATE"时取该字段（当fixed_rate_unit单位为minute，最大值60；当fixed_rate_unit单位为hour，最大值24）。
  --frequency.fixed_rate_unit
    optional    string    body    时间单位。
  --frequency.hour_of_day
    optional    integer    body    当字段type为"DAILY"或者"WEEKLY"时取该字段。
    
    DAILY：最小值：0，最大值：23
    WEEKLY：最小值：0，最大值：23
  --is_css_sql
    optional    boolean    body    是否管道符sql查询
  --recovery_policy
    optional    integer    body    恢复策略周期;默认为3
  --sql_alarm_rule_description
    optional    string    body    SQL告警信息描述
  --sql_requests.[N].custom_date.end
    optional    integer    body    **参数解释：**
    查询结束时间相对于告警计划执行时间的偏移量数值。
    **约束限制：**
    根据end_unit字段的单位将有不同的取值范围，根据单位将end换算为时间不超过1天；
    **取值范围：**
    end_unit取值为second，endt取值范围为 0-86399；
    end_unit取值为minute，end取值范围为 0-1439；
    end_unit取值为hour，end取值范围为 0-23。
    **默认取值：**
    -无。
  --sql_requests.[N].custom_date.end_unit
    optional    string    body    **参数解释：**
    查询结束时间相对于告警计划执行时间的偏移量单位。
    **约束限制：**
    整点时间即is_time_range_relative为false时end_unit不支持second。
    **取值范围：**
    - hour
    - minute
    - second
    **默认取值：**
    minute
  --sql_requests.[N].custom_date.start
    optional    integer    body    **参数解释：**
    查询起始时间相对于告警计划执行时间的偏移量数值。
    **约束限制：**
    根据start_unit字段的单位将有不同的取值范围，根据单位将start换算为时间不超过1天。
    **取值范围：**
    start_unit取值为second，start取值范围为 1-86400；
    start_unit取值为minute，start取值范围为 1-1440；
    start_unit取值为hour，start取值范围为 1-24。
    **默认取值：**
    -无。
  --sql_requests.[N].custom_date.start_unit
    optional    string    body    **参数解释：**
    查询起始时间相对于告警计划执行时间的偏移量单位。
    **约束限制：**
    整点时间即is_time_range_relative为false时start_unit不支持second。
    **取值范围：**
    - hour
    - minute
    - second
    **默认取值：**
    minute
  --sql_requests.[N].is_time_range_relative
    optional    boolean    body    **参数解释：**
    告警查询日志的时间区间为相对时间还是整点时间。（暂不开放，后续aom上线该功能后一起开放）
    **约束限制：**
    不涉及。
    **取值范围：**
    - true: 相对时间。
    - false: 整点时间。
    **默认取值：**
    true
  --sql_requests.[N].log_group_name
    optional    string    body    日志组名称
  --sql_requests.[N].log_stream_name
    optional    string    body    日志流名称
  --sql_requests.[N].search_time_range
    optional    integer    body    查询执行任务时最近数据的时间范围(当search_time_range_unit为minute，则最大值为60;当search_time_range_unit为hour，则最大值为24)
  --sql_requests.[N].search_time_range_unit
    optional    string    body    查询时间单位
  --tags.[N].key
    optional    string    body    **参数解释：**
    标签键。
    **约束限制：**
    - 标签键名称不可重复。
    - 标签是以键值对（key-value）的形式表示，key和value为一一对应关系。
    **取值范围：**
    标签键可以包含任意语种的字母、数字和空格，以及_.:=+-@字符，但首尾不能包含空格，且不能以_sys_开头；长度不能超过128个字符。
    **默认取值：**
    不涉及。
  --tags.[N].value
    optional    string    body    **参数解释：**
    标签值。
    **约束限制：**
    标签是以键值对（key-value）的形式表示，key和value为一一对应关系。
    **取值范围：**
    - 标签值可以包含任意语种的字母、数字和空格，以及_.:=+-@字符。
    - 标签值长度不能超过255个字符。
    **默认取值：**
    不涉及。
  --trigger_condition_count
    optional    integer    body    触发条件：触发次数;默认为1
  --trigger_condition_frequency
    optional    integer    body    触发条件：触发周期;默认为1
  --whether_recovery_policy
    optional    boolean    body    是否打开恢复通知;默认false
```

## 请求示例

1. 执行 `hcloud LTS UpdateSqlAlarmRule --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud LTS UpdateSqlAlarmRule --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "alarm_action_rule_name": "value",
    "alarm_rule_alias": "value",
    "condition_expression": "value",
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
    "is_css_sql": true,
    "notification_frequency": 1,
    "recovery_policy": 1,
    "sql_alarm_level": "value",
    "sql_alarm_rule_description": "value",
    "sql_alarm_rule_id": "value",
    "sql_alarm_rule_name": "value",
    "sql_requests": [
      {
        "custom_date": {
          "end": 1,
          "end_unit": "value",
          "start": 1,
          "start_unit": "value"
        },
        "is_time_range_relative": true,
        "log_group_id": "value",
        "log_group_name": "value",
        "log_stream_id": "value",
        "log_stream_name": "value",
        "search_time_range": 1,
        "search_time_range_unit": "value",
        "sql": "value"
      }
    ],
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

```bash
hcloud LTS UpdateSqlAlarmRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  alarm_action_rule_name
    string    告警行动规则名称
    >alarm_action_rule_name和notification_save_rule可以选填一个，如果都填，优先选择alarm_action_rule_name
  alarm_rule_alias
    string    规则名称
  condition_expression
    string    条件表达式
  domain_id
    string    domainId
  frequency
    string    告警统计周期
  frequency.cron_expr
    string    当字段type为"CRON"时取该字段。
  frequency.day_of_week
    integer    当字段type为"WEEKLY"时取该字段（周日~周六）。
  frequency.fixed_rate
    integer    当字段type为"FIXED_RATE"时取该字段（当fixed_rate_unit单位为minute，最大值60；当fixed_rate_unit单位为hour，最大值24）。
  frequency.fixed_rate_unit
    string    时间单位枚举值：
  frequency.hour_of_day
    integer    当字段type为"DAILY"或者"WEEKLY"时取该字段。
  frequency.type
    string    时间类型。
  is_css_sql
    boolean    是否管道符sql查询
  notification_frequency
    integer    通知频率,单位(分钟)
  projectId
    string    项目id
  recovery_policy
    integer    **参数解释：**
    恢复策略周期。
    **取值范围：**
    不涉及。
  sql_alarm_level
    string    告警级别
  sql_alarm_rule_description
    string    SQL告警信息描述
  sql_alarm_rule_id
    string    SQL告警规则id
  sql_alarm_rule_name
    string    SQL告警名称
  sql_alarm_send
    boolean    是否发送
  sql_requests
    array    SQL详细信息
  sql_requests.custom_date
    string    **参数解释：**
    根据与告警执行时间的相对时间自定义告警查询时间区间。
    **约束限制：**
    不涉及。
  sql_requests.custom_date.end
    integer    **参数解释：**
    查询结束时间相对于告警计划执行时间的偏移量数值。
    **约束限制：**
    根据end_unit字段的单位将有不同的取值范围，根据单位将end换算为时间不超过1天；
    **取值范围：**
    end_unit取值为second，endt取值范围为 0-86399；
    end_unit取值为minute，end取值范围为 0-1439；
    end_unit取值为hour，end取值范围为 0-23。
    **默认取值：**
    -无。
  sql_requests.custom_date.end_unit
    string    **参数解释：**
    查询结束时间相对于告警计划执行时间的偏移量单位。
    **约束限制：**
    整点时间即is_time_range_relative为false时end_unit不支持second。
    **取值范围：**
    - hour
    - minute
    - second
    **默认取值：**
    minute
  sql_requests.custom_date.start
    integer    **参数解释：**
    查询起始时间相对于告警计划执行时间的偏移量数值。
    **约束限制：**
    根据start_unit字段的单位将有不同的取值范围，根据单位将start换算为时间不超过1天。
    **取值范围：**
    start_unit取值为second，start取值范围为 1-86400；
    start_unit取值为minute，start取值范围为 1-1440；
    start_unit取值为hour，start取值范围为 1-24。
    **默认取值：**
    -无。
  sql_requests.custom_date.start_unit
    string    **参数解释：**
    查询起始时间相对于告警计划执行时间的偏移量单位。
    **约束限制：**
    整点时间即is_time_range_relative为false时start_unit不支持second。
    **取值范围：**
    - hour
    - minute
    - second
    **默认取值：**
    minute
  sql_requests.is_time_range_relative
    boolean    **参数解释：**
    告警查询日志的时间区间为相对时间还是整点时间。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true: 相对时间。
    - false: 整点时间。
    **默认取值：**
    true
  sql_requests.log_group_id
    string    **参数解释：**
    日志流ID。
    **取值范围：**
    不涉及。
  sql_requests.log_group_name
    string    **参数解释：**
    日志组名称。
    **取值范围：**
    不涉及。
  sql_requests.log_stream_id
    string    **参数解释：**
    日志流ID。
    **取值范围：**
    不涉及。
  sql_requests.log_stream_name
    string    **参数解释：**
    日志流名称。
    **取值范围：**
    不涉及。
  sql_requests.search_time_range
    integer    **参数解释：**
    查询执行告警任务时最近数据的时间范围。
    **取值范围：**
    不涉及。
  sql_requests.search_time_range_unit
    string    **参数解释：**
    查询告警时间范围单位。
    **取值范围：**
    - minute
    - hour
  sql_requests.sql
    string    **参数解释：**
    SQL语句。
    **取值范围：**
    不涉及。
  sql_requests.sql_request_title
    string    **参数解释：**
    配置告警关联的图表名称。
    **取值范围：**
    不涉及。
  tags
    array    **参数解释：**
    告警标签信息。标签是以键值对（key-value）的形式表示，key和value为一一对应关系。
  tags.key
    string    **参数解释：**
    标签键。
    **取值范围：**
    不涉及。
  tags.value
    string    **参数解释：**
    标签值。
    **取值范围：**
    不涉及。
  trigger_condition_count
    integer    **参数解释：**
    告警触发条件：满足条件次数。满足条件次数是指设置的SQL语句。
    **取值范围：**
    不涉及。
  trigger_condition_frequency
    integer    **参数解释：**
    触发条件：触发周期。
    **取值范围：**
    不涉及。
  whether_recovery_policy
    boolean    **参数解释：**
    是否打开恢复通知。
    **取值范围：**
    - true：配置告警恢复策略。
    - false：不配置告警恢复策略。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "alarm_action_rule_name": "string",
  "alarm_rule_alias": "string",
  "condition_expression": "string",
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
  "projectId": "string",
  "recovery_policy": 0,
  "sql_alarm_level": "Info",
  "sql_alarm_rule_description": "string",
  "sql_alarm_rule_id": "string",
  "sql_alarm_rule_name": "string",
  "sql_alarm_send": true,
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
      "log_stream_id": "string",
      "log_stream_name": "string",
      "search_time_range": 0,
      "search_time_range_unit": "string",
      "sql": "string",
      "sql_request_title": "string"
    }
  ],
  "tags": [
    {
      "key": "",
      "value": ""
    }
  ],
  "trigger_condition_count": 0,
  "trigger_condition_frequency": 0,
  "whether_recovery_policy": true
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "LTS.2005",
  "error_msg": "Alarm rule params validator error."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "LTS.2003",
  "error_msg": "Failed to update alarm rule."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

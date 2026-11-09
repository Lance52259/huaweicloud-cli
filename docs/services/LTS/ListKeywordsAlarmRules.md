# ListKeywordsAlarmRules

该接口用于查询关键词告警。

- 云服务：LTS（LTS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/lts/alarms/keywords-alarm-rule`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud LTS ListKeywordsAlarmRules --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  keywords_alarm_rules
    array    项目id
  keywords_alarm_rules.alarm_action_rule_name
    string    告警行动规则名称
    >alarm_action_rule_name和notification_save_rule可以选填一个，如果都填，优先选择alarm_action_rule_name
  keywords_alarm_rules.condition_expression
    string    条件
  keywords_alarm_rules.create_time
    integer    创建时间（毫秒时间戳）
  keywords_alarm_rules.domain_id
    string    domainId
  keywords_alarm_rules.frequency
    string    告警统计周期
  keywords_alarm_rules.frequency.cron_expr
    string    当字段type为"CRON"时取该字段
  keywords_alarm_rules.frequency.day_of_week
    integer    当字段type为"WEEKLY"时取该字段(周日~周六)
  keywords_alarm_rules.frequency.fixed_rate
    integer    当字段type为"FIXED_RATE"时取该字段(当fixed_rate_unit单位为minute，最大值60;当fixed_rate_unit单位为hour，最大值24)
  keywords_alarm_rules.frequency.fixed_rate_unit
    string    时间单位
  keywords_alarm_rules.frequency.hour_of_day
    integer    当字段type为"DAILY"或者"WEEKLY"时取该字段
  keywords_alarm_rules.frequency.type
    string    时间类型
  keywords_alarm_rules.keywords_alarm_level
    string    告警级别
  keywords_alarm_rules.keywords_alarm_rule_description
    string    关键词告警信息描述
  keywords_alarm_rules.keywords_alarm_rule_id
    string    关键词告警id
  keywords_alarm_rules.keywords_alarm_rule_name
    string    关键词告警名称
  keywords_alarm_rules.keywords_requests
    array    关键词详细信息
  keywords_alarm_rules.keywords_requests.condition
    string    **参数解释：**
    告警查询条件。
    **取值范围：**
     <、- >、 <=、>=
  keywords_alarm_rules.keywords_requests.conditions
    array    **参数解释：**
    支持根据不同条件触发不同级别的告警。当使用该参数时，将优先使用该参数中的条件触发告警，无视keywords_alarm_level参数以及keywords_requests中的condition、number参数。
    **约束限制：**
    不涉及。
  keywords_alarm_rules.keywords_requests.conditions.alarm_level
    string    **参数解释：**
    告警级别。
    **约束限制：**
    不涉及。
    **取值范围：**
    -   Info：提示
    -   Minor：次要
    -   Major：重要
    -   Critical：紧急
    **默认取值：**
    不涉及。
  keywords_alarm_rules.keywords_requests.conditions.condition
    string    **参数解释：**
    触发条件，即满足该条件时，会触发告警。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  keywords_alarm_rules.keywords_requests.conditions.number
    integer    **参数解释：**
    匹配条数。当关键词搜索结果的日志条数达到设定的条数时，会触发告警。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  keywords_alarm_rules.keywords_requests.custom_date
    string    **参数解释：**
    根据与告警执行时间的相对时间自定义告警查询时间区间。
    **约束限制：**
    不涉及。
  keywords_alarm_rules.keywords_requests.custom_date.end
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
  keywords_alarm_rules.keywords_requests.custom_date.end_unit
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
  keywords_alarm_rules.keywords_requests.custom_date.start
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
  keywords_alarm_rules.keywords_requests.custom_date.start_unit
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
  keywords_alarm_rules.keywords_requests.eps_id
    string    **参数解释：**
    企业项目ID。
    **取值范围：**
    不涉及。
  keywords_alarm_rules.keywords_requests.is_time_range_relative
    boolean    **参数解释：**
    告警查询日志的时间区间为相对时间还是整点时间。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true: 相对时间。
    - false: 整点时间。
    **默认取值：**
    true
  keywords_alarm_rules.keywords_requests.keywords
    string    **参数解释：**
    在日志搜索能查到的日志关键字。
    **取值范围：**
    不涉及。
  keywords_alarm_rules.keywords_requests.log_group_id
    string    **参数解释：**
    日志流ID。
    **取值范围：**
    不涉及。
  keywords_alarm_rules.keywords_requests.log_group_name
    string    **参数解释：**
    日志组名称。
    **取值范围：**
    不涉及。
  keywords_alarm_rules.keywords_requests.log_group_name_alias
    string    **参数解释：**
    日志组别名。
    **取值范围：**
    不涉及。
  keywords_alarm_rules.keywords_requests.log_stream_id
    string    **参数解释：**
    日志流ID，获取方式请参见：[获取日志组ID和日志流ID](lts_api_0014.xml)。
    **取值范围：**
    不涉及。
  keywords_alarm_rules.keywords_requests.log_stream_name
    string    **参数解释：**
    日志流名称。
    **取值范围：**
    不涉及。
  keywords_alarm_rules.keywords_requests.log_stream_name_alias
    string    **参数解释：**
    日志流别名。
    **取值范围：**
    不涉及。
  keywords_alarm_rules.keywords_requests.number
    integer    **参数解释：**
    告警匹配条数。
    **取值范围：**
    不涉及。
  keywords_alarm_rules.keywords_requests.search_time_range
    integer    **参数解释：**
    查询执行告警任务时最近数据的时间范围。
    **取值范围：**
    - 最小值：1
    - 最大值：60
  keywords_alarm_rules.keywords_requests.search_time_range_unit
    string    **参数解释：**
    查询告警时间范围单位。
    **取值范围：**
    - minute
    - hour
  keywords_alarm_rules.keywords_requests.time_range
    string    **参数解释：**
    时间范围配置。
    **约束限制：**
    此参数在请求实体中，采用json字符串格式。
  keywords_alarm_rules.keywords_requests.time_range.end_time
    integer    搜索结束时间（UTC时间，毫秒级）。
  keywords_alarm_rules.keywords_requests.time_range.end_time_lt
    boolean    搜索是否包含结束时间点，默认为false。
  keywords_alarm_rules.keywords_requests.time_range.sql_time_zone
    string    时区信息，默认为“UTC”。
  keywords_alarm_rules.keywords_requests.time_range.start_time
    integer    搜索起始时间（UTC时间，毫秒级）
  keywords_alarm_rules.keywords_requests.time_range.start_time_gt
    boolean    搜索是否包含起始时间点，默认为false。
  keywords_alarm_rules.notification_frequency
    integer    通知频率,单位(分钟)
  keywords_alarm_rules.projectId
    string    项目id
  keywords_alarm_rules.recovery_policy
    integer    恢复策略周期;默认为3
  keywords_alarm_rules.status
    string    告警状态
  keywords_alarm_rules.tags
    array    **参数解释：**
    告警标签信息。标签是以键值对（key-value）的形式表示，key和value为一一对应关系。
  keywords_alarm_rules.tags.key
    string    **参数解释：**
    标签键。
    **取值范围：**
    不涉及。
  keywords_alarm_rules.tags.value
    string    **参数解释：**
    标签值。
    **取值范围：**
    不涉及。
  keywords_alarm_rules.trigger_condition_count
    integer    触发条件：触发周期;默认为1
  keywords_alarm_rules.trigger_condition_frequency
    integer    触发条件：触发次数;默认为1
  keywords_alarm_rules.update_time
    integer    更新时间（毫秒时间戳）
  keywords_alarm_rules.whether_recovery_policy
    boolean    是否打开恢复通知;默认false
```

## 输出示例

### 成功响应示例（HTTP 200）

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
      "status": "RUNNING  启用",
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
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "LTS.2008",
  "error_msg": "Find Alarm rule failed."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

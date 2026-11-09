# CreateKeywordsAlarmRule

该接口用于创建关键词告警，目前每个帐户最多可以创建共200个关键词告警与SQL告警。

- 云服务：LTS（LTS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/lts/alarms/keywords-alarm-rule`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --domain_id
    required    string    body    domainId
  --frequency.type
    required    string    body    时间类型
  --keywords_alarm_level
    required    string    body    告警级别
  --keywords_alarm_rule_name
    required    string    body    关键词告警名称
    
    >不能以点和下划线开头或以点结尾。
  --keywords_requests.[N].condition
    required    string    body    条件
  --keywords_requests.[N].keywords
    required    string    body    关键词
  --keywords_requests.[N].log_group_id
    required    string    body    日志组id
  --keywords_requests.[N].log_stream_id
    required    string    body    日志流id
  --keywords_requests.[N].number
    required    integer    body    行数
  --keywords_requests.[N].search_time_range
    required    integer    body    查询执行任务时最近数据的时间范围，最大值为60
  --keywords_requests.[N].search_time_range_unit
    required    string    body    查询时间单位
  --notification_frequency
    required    integer    body    通知频率,单位(分钟)
  --alarm_action_rule_name
    optional    string    body    告警行动规则名称
    >alarm_action_rule_name和notification_save_rule可以选填一个，如果都填，优先选择alarm_action_rule_name
  --enterprise_project_id
    optional    string    body    **参数解释：**
    企业项目id信息。
    **约束限制：**
    不涉及。
  --frequency.cron_expr
    optional    string    body    当字段type为"CRON"时取该字段
  --frequency.day_of_week
    optional    integer    body    当字段type为"WEEKLY"时取该字段(周日~周六)
  --frequency.fixed_rate
    optional    integer    body    当字段type为"FIXED_RATE"时取该字段(当fixed_rate_unit单位为minute，最大值60;当fixed_rate_unit单位为hour，最大值24)
  --frequency.fixed_rate_unit
    optional    string    body    时间单位
  --frequency.hour_of_day
    optional    integer    body    当字段type为"DAILY"或者"WEEKLY"时取该字段
  --keywords_alarm_rule_description
    optional    string    body    关键词告警信息描述
  --keywords_requests.[N].conditions.[N].alarm_level
    optional    string    body    **参数解释：**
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
  --keywords_requests.[N].conditions.[N].condition
    optional    string    body    **参数解释：**
    触发条件，即满足该条件时，会触发告警。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --keywords_requests.[N].conditions.[N].number
    optional    integer    body    **参数解释：**
    匹配条数。当关键词搜索结果的日志条数达到设定的条数时，会触发告警。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --keywords_requests.[N].custom_date.end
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
  --keywords_requests.[N].custom_date.end_unit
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
  --keywords_requests.[N].custom_date.start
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
  --keywords_requests.[N].custom_date.start_unit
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
  --keywords_requests.[N].is_time_range_relative
    optional    boolean    body    **参数解释：**
    是否是相对时间。（暂不开放，后续aom上线该功能后一起开放）
    **约束限制：**
    不涉及。
    **取值范围：**
    - true
    - false
    **默认取值：**
    true
  --keywords_requests.[N].log_group_name
    optional    string    body    日志组名称
  --keywords_requests.[N].log_stream_name
    optional    string    body    日志流名称
  --recovery_policy
    optional    integer    body    恢复策略周期;默认为3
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

1. **获取操作参数JSON骨架**

执行 `hcloud LTS CreateKeywordsAlarmRule --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud LTS CreateKeywordsAlarmRule --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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
        "key": "",
        "value": ""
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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud LTS CreateKeywordsAlarmRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  keywords_alarm_rule_id
    string    告警规则id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "keywords_alarm_rule_id": "string"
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
  "error_code": "LTS.2001",
  "error_msg": "Failed to create alarm rule."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

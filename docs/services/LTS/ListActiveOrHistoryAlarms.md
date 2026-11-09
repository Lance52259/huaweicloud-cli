# ListActiveOrHistoryAlarms

该接口用于查询告警列表

- 云服务：LTS（LTS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/{{domain_id}}/lts/alarms/sql-alarm/query`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --domain_id
    required    string    path    domainId
  --type
    required    string    query    是活动告警还是历史告警
  --limit
    optional    integer    query    每页数据量
  --marker
    optional    string    query    取值为上一页数据的最后一条记录的id(填写上一页数据返回得previous_marker或者next_marker值。)
  --whether_custom_field
    required    boolean    body    是否自定义查询时间段
  --alarm_level_ids.[N]
    optional    array<string>    body    告警级别("Critical","Major","Minor","Info")
  --end_time
    optional    integer    body    自定义时间段结束时间(时间戳)
  --search
    optional    string    body    关键字检索条件
  --sort.order
    optional    string    body    排序顺序
  --sort.order_by.[N]
    optional    array<string>    body    排序字段
  --start_time
    optional    integer    body    自定义时间段开始时间(时间戳)
  --step
    optional    integer    body    关键字检索条件
  --time_range
    optional    string    body    非自定义时间段时间范围(单位为分钟)
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud LTS ListActiveOrHistoryAlarms --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud LTS ListActiveOrHistoryAlarms --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "alarm_level_ids": [
      {}
    ],
    "end_time": 1628327321403,
    "search": "value",
    "sort": {
      "order": "value",
      "order_by": [
        {}
      ]
    },
    "start_time": 1628327321403,
    "step": 1,
    "time_range": "value",
    "whether_custom_field": true
  },
  "path": {
    "domain_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value",
    "type": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud LTS ListActiveOrHistoryAlarms --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  events
    array    告警信息
  events.annotations
    object    告警详情
  events.annotations.alarm_action_rule_name
    string    **参数解释：**
    告警行动规则名称。
    **取值范围：**
    不涉及。
  events.annotations.alarm_rule_alias
    string    **参数解释：**
    告警规则别名。
    **取值范围：**
    不涉及。
  events.annotations.alarm_rule_url
    string    **参数解释：**
    告警规则url。
    **取值范围：**
    不涉及。
  events.annotations.alarm_status
    string    **参数解释：**
    告警触发状态。
    **取值范围：**
    - 触发(firing)
    - 恢复(resolved)
  events.annotations.condition_expression
    string    **参数解释：**
    告警触发条件表达式。
    **取值范围：**
    不涉及。
  events.annotations.condition_expression_with_value
    string    **参数解释：**
    告警触发表达式带值。例如：条件表达式为pv > 0，则condition_expression_with_value取值为：100 > 0。
    **取值范围：**
    不涉及。
  events.annotations.current_value
    string    当前值
  events.annotations.frequency
    string    **参数解释：**
    告警统计周期。
    **取值范围：**
    不涉及。
  events.annotations.log_info
    string    日志组/流id,名称
  events.annotations.message
    string    告警列表详情
  events.annotations.notification_frequency
    string    **参数解释：**
    通知频率。
    **取值范围：**
    不涉及。
  events.annotations.old_annotations
    string    (sql/关键词)告警详情原始数据
  events.annotations.record_id
    string    **参数解释：**
    告警ID。
    **取值范围：**
    不涉及。
  events.annotations.recovery_policy
    boolean    **参数解释：**
    是否开启告警恢复开关。
    **取值范围：**
    - true： 开启告警恢复
    - false： 关闭告警恢复
  events.annotations.results
    array    **参数解释：**
    告警通知的详细信息。
  events.annotations.results.eps_id
    string    **参数解释：**
    企业项目ID。
    **取值范围：**
    不涉及。
  events.annotations.results.log_group_name
    string    **参数解释：**
    日志组名称。
    **取值范围：**
    不涉及。
  events.annotations.results.log_group_name_alias
    string    **参数解释：**
    日志组别名。
    **取值范围：**
    不涉及。
  events.annotations.results.log_stream_name
    string    **参数解释：**
    日志流名称。
    **取值范围：**
    不涉及。
  events.annotations.results.log_stream_name_alias
    string    **参数解释：**
    日志流别名。
    **取值范围：**
    不涉及。
  events.annotations.results.time
    string    **参数解释：**
    告警统计周期，例如：1小时。
    **取值范围：**
    不涉及。
  events.annotations.type
    string    **参数解释：**
    告警规则类型。
    **取值范围：**
    - sql： sql告警
    - keywords： 关键词告警
  events.arrives_at
    integer    到达时间(时间戳)
  events.ends_at
    integer    告警清除时间(时间戳)
  events.id
    string    告警id
  events.metadata
    object    告警信息
  events.metadata.event_id
    string    告警id
  events.metadata.event_name
    string    告警名称
  events.metadata.event_severity
    string    告警级别
  events.metadata.event_subtype
    string    **参数解释：**
    告警类型。
    **取值范围：**
    - sql： sql告警
    - keywords：关键词告警
  events.metadata.event_type
    string    告警类型
  events.metadata.log_group_name
    string    日志组原始名称
  events.metadata.log_stream_name
    string    日志流原始名称
  events.metadata.lts_alarm_type
    string    告警规则类型(SQL/关键词)
  events.metadata.resource_id
    string    日志组/流名称
  events.metadata.resource_provider
    string    告警源
  events.metadata.resource_type
    string    资源类型
  events.starts_at
    integer    告警产生时间(时间戳)
  events.timeout
    integer    告警自动清除时间(时间戳)
  events.type
    string    告警规则类型(SQL/关键词)
  page_info
    object    分页详情
  page_info.current_count
    string    本页返回条目数量
  page_info.next_marker
    string    返回下一页查询地址(为空时，代表后面没有数据)
  page_info.previous_marker
    string    返回前一页查询地址
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "events": [
    {
      "annotations": {
        "alarm_action_rule_name": "string",
        "alarm_rule_alias": "string",
        "alarm_rule_url": "string",
        "alarm_status": "string",
        "condition_expression": "string",
        "condition_expression_with_value": "string",
        "current_value": "string",
        "frequency": "string",
        "log_info": "string",
        "message": "string",
        "notification_frequency": "string",
        "old_annotations": "string",
        "record_id": "string",
        "recovery_policy": true,
        "results": [
          {
            "eps_id": "string",
            "log_group_name": "string",
            "log_group_name_alias": "string",
            "log_stream_name": "string",
            "log_stream_name_alias": "string",
            "time": "string"
          }
        ],
        "type": "string"
      },
      "arrives_at": 1628327321403,
      "ends_at": 1628327321403,
      "id": "string",
      "metadata": {
        "event_id": "string",
        "event_name": "string",
        "event_severity": "string",
        "event_subtype": "string",
        "event_type": "string",
        "log_group_name": "string",
        "log_stream_name": "string",
        "lts_alarm_type": "string",
        "resource_id": "string",
        "resource_provider": "string",
        "resource_type": "string"
      },
      "starts_at": 1628327321403,
      "timeout": 1628327321403,
      "type": "string"
    }
  ],
  "page_info": {
    "current_count": "string",
    "next_marker": "string",
    "previous_marker": "string"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

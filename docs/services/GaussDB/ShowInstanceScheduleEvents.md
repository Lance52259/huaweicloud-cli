# ShowInstanceScheduleEvents

获取事件列表。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/schedule-events`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**：            
    
    请求语言类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - en-us：英文。
    - zh-cn：中文。
    
    **默认取值**：
    
    en-us。
  --id
    optional    string    query    **参数解释**：
    
    事件ID。
    
    您可以登录管理控制台，在事件管理列表中查看事件ID。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由英文字母、数字组成，前面为UUID，后缀为ev07，长度为36个字符。
    
    **默认取值**：
    
    不涉及。
  --instance_id
    optional    string    query    **参数解释**：
    
    实例ID，此参数是实例的唯一标识。
    
    获取方法请参见[查询实例列表](https://support.huaweicloud.com/api-taurusdb/ListGaussMySqlInstancesUnifyStatus.html)。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由英文字母、数字组成，后缀为in07，长度为36个字符。
    
    **默认取值**：
    
    不涉及。
  --level
    optional    string    query    **参数解释**：
    
    事件级别。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - critical：紧急。
    - major：重要。
    - minor：一般。
    - info：提示。
    
    **默认取值**：
    
    不涉及。
  --limit
    optional    integer    query    **参数解释**：            
    
    查询记录数。
    
    **约束限制**：
    
    必须为整数，不能为负数。
    
    **取值范围**：
    
    1-100。
    
    **默认取值**：
    
    10。
  --offset
    optional    integer    query    **参数解释**：            
    
    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询。
    
    **约束限制**：
    
    必须为整数，不能为负数。
    
    **取值范围**：
    
    ≥0
    
    **默认取值**：
    
    0。
  --order
    optional    string    query    **参数解释**：
    
    响应列表根据sort_field字段的排序方式（升序/降序）。
    
    **约束限制**：
    
    sort_field不为空时生效。
    
    **取值范围**：
    
    - asc：升序排列。
    - desc：降序排列。
    
    **默认取值**：
    
    不涉及。
  --sort_field
    optional    string    query    **参数解释**：
    
    响应列表排序字段。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - created_time：创建时间。
    - updated_time：更新时间。
    - execution_time_window：执行时间窗。
    - execute_time： 执行时间。
    
    **默认取值**：
    
    不涉及。
  --status
    optional    string    query    **参数解释**：
    
    事件状态。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - inquiring：待授权。
    - scheduled：待执行。
    - executing：执行中。
    - completed：执行完成。
    - canceled：事件关闭。
    - failed：执行失败。
    
    **默认取值**：
    
    不涉及。
  --type
    optional    string    query    **参数解释**：
    
    事件类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - system.lifecycle.rebuild_node：备机重建事件。
    - system.lifecycle.db_upgrade：数据库内核小版本升级事件。
    - system.scheduled_event.high_cpu_memory：实例CPU或内存高负载事件，需要变更实例规格。
    
    **默认取值**：
    
    不涉及。
```

## 请求示例

1. 执行 `hcloud GaussDB ShowInstanceScheduleEvents --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB ShowInstanceScheduleEvents --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "id": "value",
    "instance_id": "value",
    "level": "value",
    "limit": 1,
    "offset": 1,
    "order": "value",
    "sort_field": "value",
    "status": "value",
    "type": "value"
  }
}
```

```bash
hcloud GaussDB ShowInstanceScheduleEvents --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    **参数解释**：
    
    事件总数。
    
    **取值范围**：
    
    不涉及。
  inquiring_count
    integer    **参数解释**：
    
    待授权的事件数。
    
    **取值范围**：
    
    不涉及。
  schedule_count
    integer    **参数解释**：
    
    待执行的事件数。
    
    **取值范围**：
    
    不涉及。
  executing_count
    integer    **参数解释**：
    
    正在执行的事件数。
    
    **取值范围**：
    
    不涉及。
  failed_count
    integer    **参数解释**：
    
    执行失败的事件数。
    
    **取值范围**：
    
    不涉及。
  events.[N].id
    string    **参数解释**：
    
    事件ID。
    
    **取值范围**：
    
    只能由英文字母、数字组成，前面为UUID，后缀为ev07，长度为36个字符。
  events.[N].category
    string    **参数解释**：
    
    事件类别。
    
    **取值范围**：
    
    Maintenance：计划内运维事件。
  events.[N].impact
    string    **参数解释**：
    
    事件影响。
    
    **取值范围**：
    
    不涉及。
  events.[N].status
    string    **参数解释**：
    
    事件状态。
    
    **取值范围**：
    
      - inquiring：待授权。
      - scheduled：待执行。
      - executing：执行中。
      - completed：执行完成。
      - canceled：事件关闭。
      - failed：执行失败。
  events.[N].reason
    string    **参数解释**：
    
    事件原因。
    
    **取值范围**：
    
    不涉及。
  events.[N].level
    string    **参数解释**：
    
    事件级别。
    
    **取值范围**：
    
    - critical：紧急。
    - major：重要。
    - minor：一般。
    - info：提示。
  events.[N].instance_id
    string    **参数解释**：
    
    实例ID。
    
    **取值范围**：
    
    只能由英文字母、数字组成，前面为UUID，后缀为in07，长度为36个字符。
  events.[N].instance_name
    string    **参数解释**：
    
    实例名称。
    
    **取值范围**：
    
    最小为4个字符，最大为64个字符且不超过64个字节（注意：一个中文字符占用3个字节），必须以字母或中文开头，区分大小写，可以包含字母、数字、中划线、下划线或中文，不能包含其他特殊字符。
  events.[N].db_type
    string    **参数解释**：
    
    引擎名称。
    
    **取值范围**：
    
    taurus：TaurusDB企业版。
  events.[N].created_time
    string    **参数解释**：
    
    创建时间。UTC，格式为“yyyy-mm-ddThh:mm:ssZ”。
    其中，T指某个时间的开始；Z指时区偏移量，例如偏移1个小时显示为+0100。
    
    **取值范围**：
    
    不涉及。
  events.[N].updated_time
    string    **参数解释**：
    
    更新时间。UTC，格式为“yyyy-mm-ddThh:mm:ssZ”。
    其中，T指某个时间的开始；Z指时区偏移量，例如偏移1个小时显示为+0100。
    
    **取值范围**：
    
    不涉及。
  events.[N].type
    string    **参数解释**：
    
    事件类型。
    
    **取值范围**：
    
    - system.lifecycle.rebuild_node：备机重建事件。
    - system.lifecycle.db_upgrade：数据库内核小版本升级事件。
    - system.scheduled_event.high_cpu_memory：实例CPU或内存高负载事件，需要变更实例规格。
  events.[N].extend_info
    string    **参数解释**：
    
    扩展信息。
    
    **取值范围**：
    
    不涉及。
  events.[N].execute_time
    string    **参数解释**：
    
    事件的执行时间。UTC，格式为“yyyy-mm-ddThh:mm:ssZ”。
    其中，T指某个时间的开始；Z指时区偏移量，例如偏移1个小时显示为+0100。
    
    **取值范围**：
    
    不涉及。
  events.[N].execution_time_window.planned_execution_day
    string    **参数解释**：
    
    计划执行日期，格式为：“yyyy-MM-dd”。
    
    **取值范围**：
    
    不涉及。
  events.[N].execution_time_window.start_time
    string    **参数解释**：
    
    事件执行窗口开始时间，格式为 "hh:mm"。
    
    **取值范围**：
    
    不涉及。
  events.[N].execution_time_window.end_time
    string    **参数解释**：
    
    事件执行窗口结束时间，格式为 "hh:mm"。
    
    **取值范围**：
    
    不涉及。
  events.[N].event_entities.[N].event_entity_id
    string    **参数解释**：
    
    事件对象ID。
    
    **取值范围**：
    
    实例ID或者节点ID。只能由英文字母、数字组成，后缀为in07或no07，长度为36个字符。
  events.[N].event_entities.[N].event_entity_status
    string    **参数解释**：
    
    事件对象的执行状态。
    
    **取值范围**：
    
      - inquiring：待授权。
      - scheduled：待执行。
      - executing：执行中。
      - completed：执行完成。
      - canceled：事件关闭。
      - failed：执行失败。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "events": [
    {
      "category": "Maintenance",
      "created_time": "2025-12-15T13:00:00Z",
      "db_type": "taurus,",
      "event_entities": [
        {
          "event_entity_id": "9b8c6f2c77d04327b131bc704e9cfc02no07",
          "event_entity_status": "scheduled"
        },
        {
          "event_entity_id": "9b8c6f2c77d04327b131bc704e9cfc02no07",
          "event_entity_status": "scheduled"
        }
      ],
      "execute_time\"": "2025-12-16T13:00:56Z",
      "execution_time_window": {
        "end_time": "02:00",
        "planned_execution_day": "2025-12-30T00:05:00Z",
        "start_time": "01:00"
      },
      "id": "6d33540dff4b428abccf00114e071fbcev07",
      "impact": "The instance is temporarily interrupted during the rebuild.",
      "instance_id": "4d9386406bdd481da555e7c16b8e0599in07",
      "instance_name": "Taurusdb-2c7a",
      "level": "major",
      "reason": "The virtual machine has a container escape security risk. The      TaurusDB instance needs to rebuild node.",
      "status": "completed",
      "type": "system.lifecycle.rebuild_node",
      "updated_time": "2025-12-16T13:08:25Z"
    }
  ],
  "executing_count": 0,
  "failed_count": 0,
  "inquering_count": 0,
  "schedule_count": 0,
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

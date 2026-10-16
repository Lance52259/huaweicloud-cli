# ListEvents

查询事件列表

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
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
    optional    string    header    **参数解释**:
    请求语言类型。
    **约束限制**:
    不涉及。
    **取值范围**:
    - en-us
    - zh-cn
    
    **默认取值**:
    en-us。
  --id
    optional    string    query    **参数解释**:
    事件ID。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --instance_id
    optional    string    query    **参数解释**:
    实例ID。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --level
    optional    string    query    **参数解释**:
    事件级别。
    **约束限制**:
    不涉及。
    **取值范围**:
    - CRITICAL：紧急
    - MAJOR：重要
    - MINOR：一般
    - INFO：提示
    
    **默认取值**:
    不涉及。
  --limit
    optional    integer    query    **参数解释**:
    查询记录数。
    **约束限制**:
    不能为负数。
    **取值范围**:
    最小值为1，最大值为100。
    **默认取值**:
    10。
  --offset
    optional    integer    query    **参数解释**:
    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询。
    **约束限制**:
    必须为数字，不能为负数。
    **取值范围**:
    不涉及。
    **默认取值**:
    0。
  --order
    optional    string    query    **参数解释**:
    排序顺序。
    **约束限制**:
    不涉及。
    **取值范围**:
    - DESC：降序
    - ASC：升序
    
    **默认取值**:
    DESC。
  --sort_field
    optional    string    query    **参数解释**:
    排序字段。
    **约束限制**:
    不涉及。
    **取值范围**:
    - planned_execution_time：计划执行时间
    - created_time：创建时间
    - latest_execution_time：最晚执行时间
    
    **默认取值**:
    不涉及。
  --status
    optional    string    query    **参数解释**:
    事件状态。
    **约束限制**:
    不涉及。
    **取值范围**:
    - WAITING：等待中
    - INQUIRING：待授权
    - SCHEDULED：待执行
    - EXECUTING：执行中
    - COMPLETED：已完成
    - FAILED：失败
    - CANCELED：已取消
    
    **默认取值**:
    不涉及。
  --type
    optional    string    query    **参数解释**:
    事件类型。
    **约束限制**:
    不涉及。
    **取值范围**:
    - RESTAT_NODE：重启实例节点
    
    **默认取值**:
    不涉及。
```

## 请求示例

1. 执行 `hcloud GaussDBforopenGauss ListEvents --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforopenGauss ListEvents --skeleton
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
hcloud GaussDBforopenGauss ListEvents --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    **参数解释**:
    事件总数。
    **取值范围**:
    不涉及。
  inquiring_count
    integer    **参数解释**:
    待授权的事件数。
    **取值范围**:
    不涉及。
  schedule_count
    integer    **参数解释**:
    待执行的事件数。
    **取值范围**:
    不涉及。
  executing_count
    integer    **参数解释**:
    正在执行的事件数。
    **取值范围**:
    不涉及。
  failed_count
    integer    **参数解释**:
    执行失败的事件数。
    **取值范围**:
    不涉及。
  events.[N].id
    string    **参数解释**:
    事件ID。
    **取值范围**:
    不涉及。
  events.[N].instance_id
    string    **参数解释**:
    实例ID。
    **取值范围**:
    不涉及。
  events.[N].instance_name
    string    **参数解释**:
    实例名称。
    **取值范围**:
    不涉及。
  events.[N].db_type
    string    **参数解释**:
    数据库类型。
    **取值范围**:
    不涉及。
  events.[N].created_time
    string    **参数解释**:
    创建时间，格式为"yyyy-mm-ddThh:mm:ssZ"。其中，T指某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。
    **取值范围**:
    不涉及。
  events.[N].update_time
    string    **参数解释**:
    更新时间，格式为"yyyy-mm-ddThh:mm:ssZ"。其中，T指某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。
    **取值范围**:
    不涉及。
  events.[N].type
    string    **参数解释**:
    事件类型。
    **取值范围**:
    - RESTAT_NODE：重启实例节点
  events.[N].impact
    string    **参数解释**:
    事件对业务的影响。
    **取值范围**:
    不涉及。
  events.[N].status
    string    **参数解释**:
    事件状态。
    **取值范围**:
    - WAITING：等待中
    - INQUIRING：待授权
    - SCHEDULED：待执行
    - EXECUTING：执行中
    - COMPLETED：已完成
    - FAILED：失败
    - CANCELED：已取消
  events.[N].reason
    string    **参数解释**:
    事件发生的原因。
    **取值范围**:
    不涉及。
  events.[N].execution_time_window.planned_execution_time
    string    **参数解释**:
    计划执行时间，格式为"yyyy-mm-ddThh:mm:ssZ"。其中，T指某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。
    **取值范围**:
    不涉及。
  events.[N].execution_time_window.start_time
    string    **参数解释**:
    执行时间窗口开始时间，格式为"yyyy-mm-ddThh:mm:ssZ"。其中，T指某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。
    **取值范围**:
    不涉及。
  events.[N].execution_time_window.end_time
    string    **参数解释**:
    执行时间窗口结束时间，格式为"yyyy-mm-ddThh:mm:ssZ"。其中，T指某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。
    **取值范围**:
    不涉及。
  events.[N].level
    string    **参数解释**:
    事件级别。
    **取值范围**:
    - CRITICAL：紧急
    - MAJOR：重要
    - MINOR：一般
    - INFO：提示
  events.[N].execute_time
    string    **参数解释**:
    事件执行时间，格式为"yyyy-mm-ddThh:mm:ssZ"。其中，T指某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。
    **取值范围**:
    不涉及。
  events.[N].latest_execution_time
    string    **参数解释**:
    最晚执行时间，事件将在该时间之前执行。格式为"yyyy-mm-ddThh:mm:ssZ"。其中，T指某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。
    **取值范围**:
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "events": [
    {
      "created_time": "2024-06-30T09:04:35+0800",
      "db_type": "postgresql",
      "execute_time": "",
      "execution_time_window": {
        "end_time": "2024-06-30T24:00:00+0800",
        "planned_execution_time": "2024-06-30T23:00:00+0800",
        "start_time": "2024-06-30T22:00:00+0800"
      },
      "id": "created_time",
      "impact": "Instance Intermittent Disconnection",
      "instance_name": "TestInstance",
      "latest_execution_time": "",
      "level": "MAJOR",
      "reason": "ECS_RESTART",
      "status": "INQUIRING",
      "type": "RESTAT_NODE",
      "update_time": "2024-06-30T09:04:35+0800"
    }
  ],
  "executing_count": 0,
  "failed_count": 0,
  "inquiring_count": 1,
  "schedule_count": 0,
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

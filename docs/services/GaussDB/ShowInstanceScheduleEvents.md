# ShowInstanceScheduleEvents

获取事件列表。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/schedule-events`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud GaussDB ShowInstanceScheduleEvents --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB ShowInstanceScheduleEvents --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GaussDB ShowInstanceScheduleEvents --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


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
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例不存在"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例不存在"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

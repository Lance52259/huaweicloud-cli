# ListScheduleEvents

查询事件列表

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/schedule-events`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    optional    string    query    **参数解释**：
    
    事件ID。
    
    **约束限制**：
    
    不涉及。
  --instance_id
    optional    string    query    **参数解释**：
    
    实例ID。
    
    **约束限制**：
    
    不涉及。
  --level
    optional    string    query    **参数解释**：
    
    事件级别
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    CRITICAL 紧急；MAJOR 重要；MINOR 一般；INFO 提示。
  --limit
    optional    integer    query    **参数解释**：
    
    查询记录数。默认为10，不能为负数，最小值为1，最大值为100。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及
    
    **默认取值**：
    
    10
  --offset
    optional    integer    query    **参数解释**：
    
    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询），必须为数字，不能为负数。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及
    
    **默认取值**：
    
    0
  --order
    optional    string    query    **参数解释**：
    
    排序顺序
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    DESC 降序；ASC升序
    
     **默认取值**：
    
    DESC 降序
  --sort_field
    optional    string    query    **参数解释**：
    
    排序字段，支持planned_execution_time、created_time、latest_execution_time。
    
    **约束限制**：
    
    不涉及。
  --status
    optional    string    query    **参数解释**：
    
    事件状态
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    枚举值：WAITING 等待中；INQUIRING 待授权; SCHEDULED 待执行; EXECUTING 执行中; COMPLETED 已完成; FAILED 失败; CANCELED 已取消。
  --type
    optional    string    query    **参数解释**：
    
    事件类型
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    枚举值：RESTAT_NODE 重启实例节点。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud RDS ListScheduleEvents --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS ListScheduleEvents --skeleton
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
hcloud RDS ListScheduleEvents --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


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
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

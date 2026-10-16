# BatchExecuteEvents

操作EG事件中心通知的事件

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/schedule-events`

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
    
    - en-us
    - zh-cn
    **默认取值**：
    
    en-us。
  --event_instances.[N].event_id
    required    string    body    **参数解释**：
    
    事件id
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
  --event_instances.[N].instance_id
    required    string    body    **参数解释**：
    
    实例id
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
  --operation_type
    required    string    body    **参数解释**：
    
    事件操作类型：cancel|execute|reservation
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
  --event_schedule_window.end_time
    optional    string    body    **参数解释**：
    
    计划执行窗口结束时间
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
  --event_schedule_window.planned_day
    optional    string    body    **参数解释**：
    
    计划执行日期 yyyy-MM-dd
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
  --event_schedule_window.start_time
    optional    string    body    **参数解释**：
    
    计划执行窗口开始时间
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
```

## 请求示例

1. 执行 `hcloud RDS BatchExecuteEvents --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS BatchExecuteEvents --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "event_instances": [
      {
        "event_id": "value",
        "instance_id": "value"
      }
    ],
    "event_schedule_window": {
      "end_time": "value",
      "planned_day": "value",
      "start_time": "value"
    },
    "operation_type": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud RDS BatchExecuteEvents --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  results
    array    **参数解释**：
    
    事件操作响应结果
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
  results.error_code
    string    **参数解释**：
    
    错误码
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
  results.error_msg
    string    **参数解释**：
    
    错误信息
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
  results.id
    string    **参数解释**：
    
    事件id
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
  results.instance_id
    string    **参数解释**：
    
    实例id
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
  results.job_id
    string    **参数解释**：
    
    任务id
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
  results.success
    boolean    **参数解释**：
    
    是否成功
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "results": [
    {
      "error_code": "string",
      "error_msg": "string",
      "id": "string",
      "instance_id": "string",
      "job_id": "string",
      "success": true
    }
  ]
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

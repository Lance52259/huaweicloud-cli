# BatchExecuteEvents

操作EG事件中心通知事件

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/schedule-events`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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
  --event_instances.[N].event_id
    required    string    body    **参数解释**:
    事件ID。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --event_instances.[N].instance_id
    required    string    body    **参数解释**:
    实例ID。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --operation_type
    required    string    body    **参数解释**:
    事件操作类型。
    **约束限制**:
    不涉及。
    **取值范围**:
    - cancel：取消事件
    - execute：立即执行
    - reservation：预约执行时间窗口
    
    **默认取值**:
    不涉及。
  --event_schedule_window.end_time
    optional    string    body    **参数解释**:
    计划执行窗口结束时间。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --event_schedule_window.planned_day
    optional    string    body    **参数解释**:
    计划执行日期，格式为yyyy-MM-dd。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --event_schedule_window.start_time
    optional    string    body    **参数解释**:
    计划执行窗口开始时间。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GaussDBforopenGauss BatchExecuteEvents --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforopenGauss BatchExecuteEvents --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "event_instances": [
      {
        "event_id": "string",
        "instance_id": "string"
      }
    ],
    "event_schedule_window": {
      "end_time": "string",
      "planned_day": "string",
      "start_time": "string"
    },
    "operation_type": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GaussDBforopenGauss BatchExecuteEvents --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  results.[N].id
    string    **参数解释**:
    事件ID。
    **取值范围**:
    不涉及。
  results.[N].instance_id
    string    **参数解释**:
    实例ID。
    **取值范围**:
    不涉及。
  results.[N].job_id
    string    **参数解释**:
    任务ID。
    **取值范围**:
    不涉及。
  results.[N].error_code
    string    **参数解释**:
    错误码。
    **取值范围**:
    不涉及。
  results.[N].error_msg
    string    **参数解释**:
    错误信息。
    **取值范围**:
    不涉及。
  results.[N].success
    boolean    **参数解释**:
    是否成功。
    **取值范围**:
    - true：成功
    - false：失败
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "results": [
    {
      "id": "131375c299d54da989589048900e568fev01",
      "instance_id": "a2c16e6bfd3d4d28ba41091b95488618in01",
      "success": true
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

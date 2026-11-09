# SetInstanceScheduleEvents

对事件进行授权立即执行、授权取消执行或者授权预约执行等操作。

- 云服务：GaussDB（GaussDB）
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
    optional    string    header    **参数解释**：            
    
    请求语言类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    - en-us：英文。
    - zh-cn：中文。
    
    **默认取值**：
    
    en-us。
  --event_instances.[N].event_id
    required    string    body    **参数解释**：
    
    事件ID。
    
    获取方法请参见[获取事件列表](https://support.huaweicloud.com/api-taurusdb/ShowInstanceScheduleEvents.html)。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由英文字母、数字组成，前面为UUID，后缀为ev07，长度为36个字符。
    
    **默认取值**：
    
    不涉及。
  --operation_type
    required    string    body    **参数解释**：
    
    事件操作类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - execute：授权立即执行。
    - cancel：授权取消执行。
    - reservation：授权预约执行。
    
    **默认取值**：
    
    不涉及。
  --event_schedule_window.end_time
    optional    string    body    **参数解释**：
    
    事件执行窗口结束时间。
    
    **约束限制**：
    
    格式为 "hh:mm"。当start_time有值时，该字段必传。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    “03:00”。
  --event_schedule_window.planned_day
    optional    string    body    **参数解释**：
    
    执行日期。
    
    **约束限制**：
    
    格式为“yyyy-mm-dd”。
    
    **取值范围**：
    
    大于或等于当前日期。
    
    **默认取值**：
    
    不涉及。
  --event_schedule_window.start_time
    optional    string    body    **参数解释**：
    
    事件执行窗口开始时间。
    
    **约束限制**：
    
    格式为 “hh:mm”。当end_time有值时，该字段必传。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    “01:00”。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GaussDB SetInstanceScheduleEvents --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB SetInstanceScheduleEvents --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "event_instances": [
      {
        "event_id": "c01a5645eb2c4fb6a9373542f5366e50ev07"
      }
    ],
    "event_schedule_window": {
      "end_time": "“01:00”",
      "planned_day": "SELECT",
      "start_time": "“00:00”"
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
hcloud GaussDB SetInstanceScheduleEvents --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  results.[N].event_id
    string    **参数解释**：
    
    事件ID。
    
    **取值范围**：
    
    只能由英文字母、数字组成，前面为UUID，后缀为ev07，长度为36个字符。
  results.[N].instance_id
    string    **参数解释**：
    
    实例ID。
    
    **取值范围**：
    
    只能由英文字母、数字组成，前面为UUID，后缀为in07，长度为36个字符。
  results.[N].job_id
    string    **参数解释**：
    
    创建数据同步的任务ID。
    
    **取值范围**：
    
    不涉及。
  results.[N].success
    boolean    **参数解释**：
    
    是否下发成功。
    
    **取值范围**：
    
    - true：下发成功。
    - false：下发失败。
  results.[N].error_code
    string    **参数解释**：
    
    错误码。
    
    **取值范围**：
    
    不涉及。
  results.[N].error_msg
    string    **参数解释**：
    
    错误消息。
    
    **取值范围**：
    
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "results": [
    {
      "error_code": null,
      "error_msg": null,
      "event_id": "18855d0aa0c14685998e727a70d2760cev07",
      "instance_id": "5437da4b09c9450d9a4b87432bbf1336in07",
      "job_id": "2f092208-43b4-467f-b317-11001e5667ea",
      "success": true
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

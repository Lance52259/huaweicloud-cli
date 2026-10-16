# SetInstanceScheduleEvents

对事件进行授权立即执行、授权取消执行或者授权预约执行等操作。

- 云服务：GaussDB（GaussDB）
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

1. 执行 `hcloud GaussDB SetInstanceScheduleEvents --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB SetInstanceScheduleEvents --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "event_instances": [
      {
        "event_id": "value"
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
hcloud GaussDB SetInstanceScheduleEvents --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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

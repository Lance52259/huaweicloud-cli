# ShowWorkflowScheduleList

查询工作流定时调度列表接口用于获取指定项目下所有工作流的定时调度信息。
该接口适用于以下场景：当用户需要查看项目中所有工作流的定时调度配置，以便进行任务管理和调度优化时，可以通过此接口获取定时调度列表。使用该接口的前提条件是用户已登录并具有查看工作流定时调度的权限。响应消息体中包含每个工作流的定时调度信息，如调度ID、调度时间、状态等。若用户无权限或项目下无工作流定时调度，接口将返回相应的错误信息或空列表。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/workflows/{{workflow_id}}/schedules`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workflow_id
    required    string    path    工作流的ID。
```

## 请求示例

```bash
hcloud ModelArts ShowWorkflowScheduleList --cli-profile=profileName --project_id=value --workflow_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  schedules.[N].type
    string    **参数解释**：类型，仅支持time（时间）。
    **取值范围**：不涉及。
  schedules.[N].content.{*}
    string    **参数解释**：内容。
  schedules.[N].action
    string    **参数解释**：动作，仅支持run。
    **取值范围**：不涉及。
  schedules.[N].workflow_id
    string    **参数解释**：Workflow工作流ID。
    **取值范围**：不涉及。
  schedules.[N].user_id
    string    **参数解释**：用户ID。
    **取值范围**：不涉及。
  schedules.[N].enable
    boolean    **参数解释**：定时调度信息，使能标记。
    **取值范围**：
    - true：生效
    - false：不生效
  schedules.[N].uuid
    string    **参数解释**：ID标记。
    **取值范围**：不涉及。
  schedules.[N].policies.on_failure
    string    **参数解释**：定时调度策略中的标记，失败时触发。
    **取值范围**：不涉及。
  schedules.[N].policies.on_running
    string    **参数解释**：定时调度策略中的标记，running时触发。
    **取值范围**：不涉及。
  schedules.[N].created_at
    string    **参数解释**：创建时间。
    **取值范围**：不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "schedules": [
    {
      "action": "run",
      "content": {
        "cron": "4 0 10 * * zhu",
        "method": "fixed"
      },
      "created_at": "2025-10-16T19:13:44+08:00",
      "enable": true,
      "policies": {
        "on_failure": "retry",
        "on_running": "cancel"
      },
      "type": "time",
      "user_id": "7f734f075b77497986fb4fc624bb06dd",
      "uuid": "3a1f03cd-912c-410c-a0cf-c6645c9b3f4f",
      "workflow_id": "903aaa74-69fa-4e06-94b3-3c534cf5dcc0"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

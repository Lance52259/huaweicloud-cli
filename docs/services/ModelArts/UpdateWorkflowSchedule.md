# UpdateWorkflowSchedule

更新WorkflowSchedule信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`PUT /v2/{{project_id}}/workflows/{{workflow_id}}/schedules/{{schedule_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --schedule_id
    required    string    path    工作流调度信息ID。
  --workflow_id
    required    string    path    工作流的ID。
  --content.{*}
    optional    object    body    内容。
  --enable
    optional    boolean    body    使能标志。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ModelArts UpdateWorkflowSchedule --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts UpdateWorkflowSchedule --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "content": {
      "{*}": "value"
    },
    "enable": true
  },
  "path": {
    "project_id": "value",
    "schedule_id": "value",
    "workflow_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ModelArts UpdateWorkflowSchedule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  type
    string    类型，仅支持time（时间）。
  content.{*}
    object    内容。
  action
    string    动作，仅支持run。
  workflow_id
    string    Workflow工作流ID。
  user_id
    string    用户ID。
  enable
    boolean    定时调度信息，使能标记。
  uuid
    string    ID标记。
  policies.on_failure
    string    定时调度策略中的标记，失败时触发。
  policies.on_running
    string    定时调度策略中的标记，running时触发。
  created_at
    string    创建时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "action": "run",
  "content": {
    "cron": "0 0 0 * * Thu,Tue",
    "method": "fixed"
  },
  "created_at": "2022-11-02T09:40:52.714657+08:00",
  "enable": true,
  "policies": {
    "on_failure": "retry",
    "on_running": "cancel"
  },
  "type": "time",
  "user_id": "75540c679ab44074bc100022d8a4b204",
  "uuid": "fa4ac58e-088b-4fd7-ae8c-b36fee50f884",
  "workflow_id": "f1642618-43eb-4ab1-a0b1-9cc584182c60"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

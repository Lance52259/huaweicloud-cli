# CreateWorkflowSubscriptions

为Workflow工作流添加消息订阅功能。工作流已订阅的事件发生时，会产生消息提醒。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/workflows/{{workflow_id}}/subscriptions`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workflow_id
    required    string    path    工作流的ID。
  --topic_urns.[N]
    required    array<string>    body    订阅的主题。
  --created_at
    optional    string    body    创建时间。
  --entity
    optional    string    body    订阅的主体。
  --events.[N]
    optional    array<string>    body    订阅的事件。
  --subscription_id
    optional    string    body    订阅ID，唯一性标识。创建订阅时，后台自动生成。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ModelArts CreateWorkflowSubscriptions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts CreateWorkflowSubscriptions --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "created_at": "2020-12-28T14:43:01.118131+08:00",
    "entity": "string",
    "events": [
      {}
    ],
    "subscription_id": "string",
    "topic_urns": [
      {}
    ]
  },
  "path": {
    "project_id": "value",
    "workflow_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ModelArts CreateWorkflowSubscriptions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  created_at
    string    创建时间。
  subscription_id
    string    订阅ID，唯一性标识。创建订阅时，后台自动生成。
  topic_urns.[N]
    array<string>    订阅的主题。
  entity
    string    订阅的主体。
  events.[N]
    array<string>    订阅的事件。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "created_at": "2022-11-24T17:30:48.958322+08:00",
  "entity": "238947895793875835893490",
  "events": [
    "*:failed,completed",
    "job_step:stop"
  ],
  "subscription_id": "42e8a77a-512e-4d0e-a56e-4b003db82577",
  "topic_urns": [
    "fengbin26"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

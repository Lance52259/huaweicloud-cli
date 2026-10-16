# ShowWorkflowSubscription

查询Workflow工作流已订阅的订阅信息详情。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/workflows/{{workflow_id}}/subscriptions/{{subscription_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --subscription_id
    required    string    path    工作流的消息订阅ID。
  --workflow_id
    required    string    path    工作流的ID。
```

## 请求示例

```bash
hcloud ModelArts ShowWorkflowSubscription --cli-profile=profileName --project_id=value --subscription_id=value --workflow_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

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

### 成功响应示例（HTTP 200）

```json
{
  "entity": "238947895793875835893490",
  "events": [
    "*:failed,completed",
    "job_step:stop"
  ],
  "topic_urns": [
    "fengbin26"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

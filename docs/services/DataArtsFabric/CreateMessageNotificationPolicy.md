# CreateMessageNotificationPolicy

创建消息通知策略

- 云服务：DataArtsFabric（DataArtsFabric）
- 接口版本：v1
- 请求方式：`POST /v1/workspaces/{{workspace_id}}/messages`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --workspace_id
    required    string    path    Workspace的ID
  --message_notification_policy_list.[N].message_type
    required    string    body    消息类型。job:任务执行结果。
  --message_notification_policy_list.[N].name_pattern
    required    string    body    名称样式，用来匹配消息类型中所有符合该样式的消息。比如，message_type设置为job，name_pattern设置为ray_job*，表示匹配到所有以"ray_job"开头的job发出的消息。
  --message_notification_policy_list.[N].notification_types.[N]
    required    array<string>    body    通知类型。SUCCESS:成功通知；FAILED：失败通知
  --message_notification_policy_list.[N].topic_urn
    required    string    body    消息通知主题。
```

## 请求示例

1. 执行 `hcloud DataArtsFabric CreateMessageNotificationPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsFabric CreateMessageNotificationPolicy --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "message_notification_policy_list": [
      {
        "message_type": "value",
        "name_pattern": "value",
        "notification_types": [
          {}
        ],
        "topic_urn": "value"
      }
    ]
  },
  "path": {
    "workspace_id": "value"
  }
}
```

```bash
hcloud DataArtsFabric CreateMessageNotificationPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务暂无内置错误码数据。

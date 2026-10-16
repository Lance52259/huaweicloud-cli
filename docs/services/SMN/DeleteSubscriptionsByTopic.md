# DeleteSubscriptionsByTopic

删除指定主题的订阅

- 云服务：SMN（SMN）
- 接口版本：v2
- 请求方式：`DELETE /v2/{{project_id}}/notifications/topics/{{topic_urn}}/subscriptions/{{subscription_urn}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --subscription_urn
    required    string    path    订阅者的唯一的资源标识，可通过[查询订阅者列表](ListSubscriptions.xml)获取该标识。
  --topic_urn
    required    string    path    Topic的唯一的资源标识。可以通过[查看主题列表](smn_api_51004.xml)获取该标识。
```

## 请求示例

```bash
hcloud SMN DeleteSubscriptionsByTopic --cli-profile=profileName --project_id=value --subscription_urn=value --topic_urn=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求的唯一标识ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "request_id": "513e617e04394978a8f146d45906b5aa"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

# ListNotificationTopics

该接口用于查询SMN主题

- 云服务：LTS（LTS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/lts/notifications/topics`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    required    integer    query    每页数据量，最大值为100
  --offset
    required    integer    query    查询游标，初始传入0，后续从上一次的返回值中获取
```

## 请求示例

```bash
hcloud LTS ListNotificationTopics --cli-profile=profileName --project_id=value --limit=1 --offset=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    request_id
  topic_count
    integer    topics数量
  topics
    array    主题信息
  topics.display_name
    string    Topic的显示名，推送邮件消息时，作为邮件发件人显示
  topics.name
    string    主题名称
  topics.push_policy
    integer    消息推送的策略
  topics.topic_urn
    string    Topic的唯一的资源标识。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "request_id": "string",
  "topic_count": 0,
  "topics": [
    {
      "display_name": "string",
      "name": "string",
      "push_policy": 0,
      "topic_urn": "string"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

# ListTopicDetails

查询Topic的详细信息。

- 云服务：SMN（SMN）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/notifications/topics/{{topic_urn}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --topic_urn
    required    string    path    Topic的唯一的资源标识，可通过[查询主题列表](smn_api_51004.xml)获取该标识。
```

## 请求示例

```bash
hcloud SMN ListTopicDetails --cli-profile=profileName --project_id=value --topic_urn=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  update_time
    string    更新时间。时间格式为UTC时间，YYYY-MM-DDTHH:MM:SSZ。
  push_policy
    integer    消息推送的策略。0表示发送失败，保留到失败队列，1表示直接丢弃发送失败的消息。
  create_time
    string    创建时间。时间格式为UTC时间，YYYY-MM-DDTHH:MM:SSZ。
  name
    string    创建Topic的名字。
  topic_urn
    string    Topic的唯一的资源标识。可以通过[查看主题列表获](smn_api_51004.xml)取该标识。
  display_name
    string    Topic的显示名，推送邮件消息时，作为邮件发件人显示。
  request_id
    string    请求的唯一标识ID。
  enterprise_project_id
    string    企业项目ID。
  topic_id
    string    主题ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_time": "2016-08-01T02:16:38Z",
  "display_name": "test create topic v2",
  "enterprise_project_id": "0",
  "name": "test_create_topic_v2",
  "push_policy": 0,
  "request_id": "6837531fd3f54550927b930180a706bf",
  "topic_id": "84698185946d44d08431aa441d8e2cf2",
  "topic_urn": "urn:smn:regionId:8bad8a40e0f7462f8c1676e3f93a8183:test_create_topic_v2",
  "update_time": "2016-08-01T02:16:38Z"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

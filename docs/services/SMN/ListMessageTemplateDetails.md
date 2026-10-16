# ListMessageTemplateDetails

查询模板详情，包括模板内容。

- 云服务：SMN（SMN）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/notifications/message_template/{{message_template_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --message_template_id
    required    string    path    模板唯一的资源标识，可通过查询[消息模板列表](ListMessageTemplates.xml)获取该标识。
```

## 请求示例

```bash
hcloud SMN ListMessageTemplateDetails --cli-profile=profileName --project_id=value --message_template_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  message_template_id
    string    模板ID。
  message_template_name
    string    模板名称。
  protocol
    string    模板支持的协议类型。
    
    目前支持的协议包括：
    
    “default”：默认协议。
    
    “email”：邮件传输协议。
    
    “sms”：短信传输协议。
    
    “functionstage”：FunctionGraph（函数）传输协议。
    
    “http”、“https”：HTTP/HTTPS传输协议。
  tag_names.[N]
    array<string>    模板tag列表。
    
    是消息模板“{}”内的字段，在具体使用消息模板时，可根据实际情况替为该字段赋值。
  create_time
    string    模板创建时间。 时间格式为UTC时间，YYYY-MM-DDTHH:MM:SSZ。
  update_time
    string    模板最后更新时间。时间格式为UTC时间，YYYY-MM-DDTHH:MM:SSZ。
  content
    string    模板内容。
  request_id
    string    请求的唯一标识ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "content": "(1/24)You are invited to subscribe to topic({topic_id_id4}). Click the following URL to confirm subscription:(If you do not want to subscribe to this topic, ignore this message.)",
  "create_time": "2016-08-02T08:22:20Z",
  "message_template_id": "57ba8dcecda844878c5dd5815b65d10f",
  "message_template_name": "confirm_message",
  "protocol": "https",
  "request_id": "ba79ca8f794f4f50985ce7b98a401b47",
  "tag_names": [
    "topic_id_id4"
  ],
  "update_time": "2016-08-02T08:22:25Z"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

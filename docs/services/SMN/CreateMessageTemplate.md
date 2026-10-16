# CreateMessageTemplate

创建一个模板，用户可以按照模板去发送消息，这样可以减少请求的数据量。
单用户默认可创建100个消息模板，高并发场景下，可能会出现消息模板数量超过100仍创建成功的情况，此为正常现象。

- 云服务：SMN（SMN）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/notifications/message_template`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --content
    required    string    body    模板内容，模板目前仅支持纯文本模式。模板内容不能空，最大支持256KB。
  --message_template_name
    required    string    body    创建模板的名称。只能包含大写字母、小写字母、数字、-和_，且必须由大写字母、小写字母或数字开头，长度在1到64个字符之间。
  --protocol
    optional    string    body    模板支持的协议类型。
    
    目前支持的协议包括：
    
    “default”：默认协议。
    
    “email”：邮件传输协议。
    
    “sms”：短信传输协议。
    
    “functionstage”：FunctionGraph（函数）传输协议。
    
    “http”、“https”：HTTP/HTTPS传输协议。
```

## 请求示例

```bash
hcloud SMN CreateMessageTemplate --cli-profile=profileName --project_id=value --content=value --message_template_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  request_id
    string    请求的唯一标识ID。
  message_template_id
    string    模板唯一的资源标识。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "message_template_id": "57ba8dcecda844878c5dd5815b65d10f",
  "request_id": "6a63a18b8bab40ffb71ebd9cb80d0085"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

# ListMessageTemplates

分页查询模板列表，模板列表按照创建时间进行升序排列。分页查询可以指定offset以及limit。如果不存在模板，则返回空列表。额外的查询参数分别有message_template_name和protocol。

- 云服务：SMN（SMN）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/notifications/message_template`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    取值范围：1~100，取值一般为10，20，50。功能说明：每页返回的资源个数。默认值为100。
  --message_template_name
    optional    string    query    模板的名称。
    
    只能包含大写字母、小写字母、数字、-和_，且必须由大写字母、小写字母或数字开头，长度在1到64个字符之间。
  --offset
    optional    integer    query    偏移量，偏移量为一个大于0小于资源总个数的整数，表示查询该偏移量后面的所有的资源，默认值为0。
  --protocol
    optional    string    query    模板支持的协议类型。
    
    目前支持的协议包括：
    
    “default”：默认协议。
    
    “email”：邮件传输协议。
    
    “sms”：短信传输协议。
    
    “functionstage”：FunctionGraph（函数）传输协议。
    
    “http”、“https”：HTTP/HTTPS传输协议。
```

## 请求示例

1. 执行 `hcloud SMN ListMessageTemplates --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SMN ListMessageTemplates --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "message_template_name": "value",
    "offset": 1,
    "protocol": "value"
  }
}
```

```bash
hcloud SMN ListMessageTemplates --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求的唯一标识ID。
  message_template_count
    integer    返回的模板个数。
  message_templates.[N].message_template_id
    string    模板ID。
  message_templates.[N].message_template_name
    string    模板名称。
  message_templates.[N].protocol
    string    模板协议类型。
    
    目前支持的协议包括：
    
    “email”：邮件传输协议。
    
    “sms”：短信传输协议。
    
    “functionstage”：FunctionGraph（函数）传输协议。
    
    “http”、“https”：HTTP/HTTPS传输协议。
  message_templates.[N].tag_names.[N]
    array<string>    模板tag列表
  message_templates.[N].create_time
    string    模板创建时间 时间格式为UTC时间，YYYY-MM-DDTHH:MM:SSZ。
  message_templates.[N].update_time
    string    模板最后更新时间 时间格式为UTC时间，YYYY-MM-DDTHH:MM:SSZ。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "message_template_count": 3,
  "message_templates": [
    {
      "create_time": "2016-08-02T08:22:18Z",
      "message_template_id": "79227dfdf88d4e52a1820ca1eb411635",
      "message_template_name": "confirm_message",
      "protocol": "sms",
      "tag_names": [
        "topic_urn"
      ],
      "update_time": "2016-08-02T08:22:18Z"
    },
    {
      "create_time": "2016-08-02T08:22:19Z",
      "message_template_id": "ecf63465804a4b10a0573980be78ffba",
      "message_template_name": "confirm_message",
      "protocol": "email",
      "tag_names": [
        "topic_id"
      ],
      "update_time": "2016-08-02T08:22:19Z"
    },
    {
      "create_time": "2016-08-02T08:22:20Z",
      "message_template_id": "57ba8dcecda844878c5dd5815b65d10f",
      "message_template_name": "confirm_message",
      "protocol": "https",
      "tag_names": [
        "topic_id"
      ],
      "update_time": "2016-08-02T08:22:20Z"
    }
  ],
  "request_id": "6a63a18b8bab40ffb71ebd9cb80d0085"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

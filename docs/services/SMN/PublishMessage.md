# PublishMessage

将消息发送给Topic的所有订阅端点。当返回消息ID时，该消息已被保存并开始尝试将其推送给Topic的订阅者。为确保您的消息能够成功推送到各个订阅者，请确保您的消息内容符合当地法律法规要求。
三种消息发送方式

message

message_structure

message_template_name

只需要设置其中一个，如果同时设置，生效的优先级为
message_structure > message_template_name > message。
若发布消息的主题下绑定了KMS密钥，请确保发布消息前，用户需要先在IAM处创建名为smn_kms_agency的委托，并将资源操作权限授权给SMN服务。当发布消息时，SMN会使用该委托进行创建数据密钥和解密数据密钥操作。

- 云服务：SMN（SMN）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/notifications/topics/{{topic_urn}}/publish`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --topic_urn
    required    string    path    Topic的唯一的资源标识，可通过[查询主题列表](smn_api_51004.xml)获取该标识。
  --locale
    optional    string    body    语言，发送出去的消息中SMN附加系统内容的语言，若没传入，使用账号的语言。取值范围是该局点支持的语言，比如：zh-cn,en-us等
  --message
    optional    string    body    发送的消息。消息体必须是UTF-8编码的字符串，大小至多256KB。如果订阅者是手机号码，短信长度限制为490字，超出则可能被运营商拦截。短信内容不能包含“[]”或者“【】”符号。
    说明：
    三种消息发送方式：message、message_structure、message_template_name
    
    至少设置其中一个，如果同时设置，生效的优先级为
    message_structure > message_template_name > message。
  --message_attributes.[N].name
    optional    string    body    属性名称。属性名称只能包含小写英文字母([a-z])、数字([0-9])、下划线(\_)，下划线不能出现在开始或结尾，下划线不能连续出现，长度为1到32个字符
  --message_attributes.[N].type
    optional    string    body    属性类型
    STRING：字符串（String）类型
    STRING_ARRAY：字符串数组（String.Array）类型
    PROTOCOL：协议类型
  --message_attributes.[N].value
    optional    object    body    属性值。
    当属性类型为“STRING”时，属性值只能包含中英文、数字、下划线，长度为1到32个字符。
    当属性类型为“STRING_ARRAY”时，属性值为字符串数组，数组长度为1到10，数组中的元素内容不能重复，数组中的每个字符串都只能包含中英文、数字、下划线，且长度为1到32个字符。
    当属性类型为“PROTOCOL”时，属性值为支持协议类型的字符串数组。
  --message_structure
    optional    string    body    Json格式的字符串。支持“email”、“sms”、“http”、“https”、“functiongraph”、“functionstage”、“dingding”、“wechat”、“feishu”、“welink”、“welinkRed”、“dingTalkBot”。必须设置默认的消息“default”，当匹配不到消息协议时，按“default”中的内容发送。
     - 其中，钉钉、微信、飞书、welink、dingTalkBot协议类型的消息需指定msgType字段；钉钉，微信和飞书机器人协议支持msgType为text（纯文本）和markdown（MD）格式消息，welink机器人类型暂仅支持msgType为text的纯文本消息。
    
     - 企业微信机器人对消息长度的限制请参考[官方文档](https://developer.work.weixin.qq.com/document/path/91770)。
    
    - 钉钉机器人协议支持通过at字段实现@群组成员。当您需要@群成员时，可以在isAtAll字段中传入布尔值，表示是否需要@群组内所有人。您可以在atMobiles字段中传入需要@的人的手机号列表，或在atUserIds字段中传入需要@的钉钉userID列表。当您使用atMobiles字段或atUserIds字段时，需要在消息内容中同时传入@对应手机号或userID的信息。展示效果请参考钉钉[官方文档](https://open.dingtalk.com/document/orgapp/custom-robots-send-group-messages)。钉钉群机器人消息限制在20000bytes以内，详情请参考[钉钉官方文档](https://open.dingtalk.com/document/orgapp/custom-robot-access)描述。
    
    - 飞书机器人协议的markdown消息支持通过传入color字段设置标题的底色。能够支持的color字段可参考飞书[官方文档](https://open.feishu.cn/document/common-capabilities/message-card/message-cards-content/card-header)。飞书群机器人消息限制在30KB以内，详情请参考[飞书官方文档](https://feishu.apifox.cn/doc-1944903)描述。
    
     - 个人钉钉消息对长度的限制请参考[官方文档](https://open.dingtalk.com/document/orgapp/the-robot-sends-a-group-message)。
    
    说明：
    三种消息发送方式：message、message_structure、message_template_name
    
    至少设置其中一个，如果同时设置，生效的优先级为
    message_structure > message_template_name > message。
  --message_template_name
    optional    string    body    消息模板名称，可通过[查询消息模板列表](ListMessageTemplates.xml)获取名称。
    
    说明：
    三种消息发送方式：message、message_structure、message_template_name
    
    至少设置其中一个，如果同时设置，生效的优先级为
    message_structure > message_template_name > message。
  --subject
    optional    string    body    消息标题，给邮箱订阅者发送邮件时作为邮件主题，长度不能超过512个字节。
  --tags.{*}
    optional    string    body    tag以及替换tag的参数组成的字典。消息模板中的标签对应的值。使用消息模板方式的消息发布必须携带该参数。字典中的key为消息模板中的参数名称，不超过21个字符。字典中的value为消息模板中的参数被替换后的值，不超过1KB。
  --time_to_live
    optional    string    body    指消息在SMN系统内部的最长存留时间。超过该存留时间，系统将不再发送该消息。单位是s，变量默认值是3600s，即一小时。值为正整数且小于等于3600*24。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SMN PublishMessage --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SMN PublishMessage --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "locale": "zh-cn",
    "message": "Message test message v2",
    "message_attributes": [
      {
        "name": "smn_protocol",
        "type": "PROTOCOL",
        "value": "[\"email\",\"sms\"]"
      }
    ],
    "message_structure": "{   \"default\": \"Message structure test message v2\",   \"sms\": \"Message structure test message v2\",   \"email\": \"Message structure test message v2\",   \"wechat\": \"{\\\"msgtype\\\":\\\"text\\\",\\\"text\\\":{\\\"content\\\":\\\"Message structure test message v2\\\"}}\",   \"dingding\": \"{\\\"msgtype\\\":\\\"markdown\\\",\\\"at\\\":{\\\"atMobiles\\\": [\\\"15XXXXXX\\\"],\\\"atUserIds\\\": [\\\"1234567XXX\\\"],\\\"isAtAll\\\": true},\\\"markdown\\\":{\\\"content\\\":\\\"Message structure test message v2 @15XXXXXX @1234567XXX\\\",\\\"title\\\":\\\"Message structure title\\\"}}\",   \"feishu\": \"{\\\"msgtype\\\":\\\"markdown\\\",\\\"color\\\":\\\"blue\\\",\\\"markdown\\\":{\\\"content\\\":\\\"Message structure test message v2\\\"}}\",   \"welinkRed\": \"{\\\"msgtype\\\":\\\"text\\\",\\\"text\\\":{\\\"content\\\":\\\"Message structure test message v2\\\"}}\",   \"http\": \"Message structure test message v2\",   \"https\": \"Message structure test message v2\",   \"dingTalkBot\": \"{\\\"msgtype\\\":\\\"markdown\\\",\\\"markdown\\\":{\\\"content\\\":\\\"Message structure test message v2 dingTalkBot markdown\\\",\\\"title\\\":\\\"Message structure title\\\"}}\",   \"functionstage\": \"Message structure test message v2\" }",
    "message_template_name": "confirm_message",
    "subject": "test message v2",
    "tags": {
      "{*}": "value"
    },
    "time_to_live": "3600"
  },
  "path": {
    "project_id": "value",
    "topic_urn": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SMN PublishMessage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求的唯一标识ID。
  message_id
    string    唯一的消息ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "message_id": "bf94b63a5dfb475994d3ac34664e24f2",
  "request_id": "6a63a18b8bab40ffb71ebd9cb80d0085"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

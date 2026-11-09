# AddSubscription

为指定Topic添加一个订阅者，如果订阅者的状态为未确认，则向订阅者发送一个确认的消息。待订阅者进行ConfirmSubscription确认后，该订阅者才能收到Topic发布的消息。单Topic默认可添加10000个订阅者，高并发场景下，可能会出现订阅者数量超过10000仍添加成功的情况，此为正常现象。接口是幂等的，如果添加已存在的订阅者，则返回成功，且status code为200，否则status code为201。

- 云服务：SMN（SMN）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/notifications/topics/{{topic_urn}}/subscriptions`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --topic_urn
    required    string    path    Topic的唯一的资源标识，可通过[查询主题列表](smn_api_51004.xml)获取该标识。
  --endpoint
    required    string    body    说明：
    
    http协议，接入点必须以“http://”开头，且必须为公网的IPV4地址、IPV6地址或域名地址。不支持使用内网地址，包括但不限于IPv4私有地址、IPv6本地地址、回环地址等。需确保该地址可通过公网路由访问，避免因防火墙、NAT或DNS配置导致不可达。
    
    https协议，接入点必须以“https://”开头，且必须为公网的IPV4地址、IPV6地址或域名地址。不支持使用内网地址，包括但不限于IPv4私有地址、IPv6本地地址、回环地址等。需确保该地址可通过公网路由访问，避免因防火墙、NAT或DNS配置导致不可达。
    
    email协议，接入点必须是邮件地址。
    
    sms协议，接入点必须是一个电话号码。
    
    functionstage协议，接入点必须是一个函数。
    
    functiongraph协议，接入点必须是一个函数工作流。
    
    callnotify协议，接入点必须是一个电话号码。
    
    dingding协议，接入点必须是一个钉钉自定义群机器人的地址，或添加了钉钉企业内部机器人的群组openConversationId。添加钉钉企业内部机器人对应的群组openConversationId时，该字段不能以“http://”或“https://”为开头。
    
    wechat协议，接入点必须是一个微信群机器人的地址。
    
    feishu协议，接入点必须是一个飞书群机器人的地址。
    
    welink协议，接入点必须是一个welink的群号。
    
    dingTalkBot协议，接入点必须是一个钉钉企业用户的userId。
  --protocol
    required    string    body    不同协议对应不同的endpoint（接受消息的接入点）。
    目前支持的协议包括：
    
    “email”：邮件传输协议，endpoint为邮箱地址。
    
    “sms”：短信传输协议，endpoint为手机号码。
    
    “functionstage”：FunctionGraph（函数）传输协议，endpoint为一个函数。
    
    “functiongraph”：FunctionGraph（工作流）传输协议，endpoint为由一组函数编排成的工作流。
    
    “http”、“https”：HTTP/HTTPS传输协议，endpoint为URL。
    
    “callnotify”：语音通知传输协议，endpoint为手机号码。
    
    “wechat”：微信群机器人传输协议。
    
    “dingding”：钉钉群机器人传输协议。
    
    “feishu”：飞书群机器人传输协议。
    
    “welink”：welink群机器人传输协议。
    
    “dingTalkBot”：个人钉钉传输协议。
  --extension.app_key
    optional    string    body    个人钉钉appKey字段，字符长度限制64个，仅支持字母、数字、中划线(-)、下划线(_)。当订阅协议为dingTalkBot时，该字段必选。
  --extension.app_secret
    optional    string    body    个人钉钉appSecret字段，字符长度限制128个，仅支持字母、数字、中划线(-)、下划线(_)。当订阅协议为dingTalkBot时，该字段必选。
  --extension.client_id
    optional    string    body    这是应用ID字段。当protocol值为welink时，该字段为必填字段，从welink方获取。
  --extension.client_secret
    optional    string    body    该字段为应用secret字段。当protocol值为welink时，该字段为必填字段，从welink方获取。
  --extension.header.{*}
    optional    string    body    该字段为http header字段，用户可以在字段限制范围内自定义http header，header字段内容以KV对形式存在。当使用主题发送时，已确认的订阅发送消息会携带用户自定义的http header。
    header应满足如下要求：
    key值限定为：包含英文字母([A-Za-z])、数字([0-9])、中划线(-)hyphens，中划线不得作为开头和结尾，不得连续出现。
    K/V不得超过10个
    key需要以字母开头，不能以"x-smn"开头，正确示例:abc,x-abc
    所有K/V长度总和不得超过1024个字符
    key不区分大小写
    key值不可重复
    value值限定为ASCII码，不支持中文或其他Unicode，支持空格
  --extension.keyword
    optional    string    body    该字段为关键字字段。当protocol值为feishu时，这里的keyword字段和sign_secret字段最多选其一。当用户在飞书或钉钉自定义机器人端添加关键字校验的安全策略时，这里的关键字必须是飞书或钉钉页面创建自定义机器人时所填写的关键字之一。
  --extension.robot_code
    optional    string    body    个人钉钉robotCode字段，名称：机器人编码，字符长度限制64个，仅支持字母、数字、中划线(-)、下划线(_)，一般与appKey一致。当订阅协议为dingTalkBot时，该字段必选。
  --extension.sign_secret
    optional    string    body    这是加签密钥字段。当protocol协议为feishu时，这个字段和keyword字段二者最多选其一。密钥配置必须与客户在飞书或钉钉自定义机器人的密钥配置完全一致。例如，如果在飞书端配置了密钥并且没有配置关键字，则在此处填入从飞书获取的密钥字段，如果在飞书端没有配置密钥并且配置了关键字，则不填写该字段。
  --extension.verification_code_enabled
    optional    boolean    body    是否启用验证码，默认为false。当protocol值为sms或callnotify，且该字段值设置为true时，发送订阅确认短信为验证码格式；该字段为false或者不存在时，发送的订阅确认短信为超链接格式。当protocol值为其他协议时，该字段不生效
  --remark
    optional    string    body    备注。最大支持128字节，约42个中文，必须是UTF-8编码的字符串，否则无法正常显示中文。
  --subscriptions.[N].endpoint
    optional    string    body    说明：
    
    http协议，接入点必须以“http://”开头。
    
    https协议，接入点必须以“https://”开头。
    
    email协议，接入点必须是邮件地址。
    
    sms协议，接入点必须是一个电话号码。
    
    functionstage协议，接入点必须是一个函数。
    
    functiongraph协议，接入点必须是一个函数工作流。
    
    callnotify协议，接入点必须是一个电话号码。
    
    dingding协议，接入点必须是一个钉钉自定义群机器人的地址，或添加了钉钉企业内部机器人的群组openConversationId。添加钉钉企业内部机器人对应的群组openConversationId时，该字段不能以“http://”或“https://”为开头。
    
    wechat协议，接入点必须是一个微信群机器人的地址。
    
    feishu协议，接入点必须是一个飞书群机器人的地址。
    
    welink协议，接入点必须是一个welink的群号。
  --subscriptions.[N].extension.app_key
    optional    string    body    个人钉钉appKey字段，字符长度限制64个，仅支持字母、数字、中划线(-)、下划线(_)。当订阅协议为dingTalkBot时，该字段必选。
  --subscriptions.[N].extension.app_secret
    optional    string    body    个人钉钉appSecret字段，字符长度限制128个，仅支持字母、数字、中划线(-)、下划线(_)。当订阅协议为dingTalkBot时，该字段必选。
  --subscriptions.[N].extension.client_id
    optional    string    body    这是应用ID字段。当protocol值为welink时，该字段为必填字段，从welink方获取。
  --subscriptions.[N].extension.client_secret
    optional    string    body    该字段为应用secret字段。当protocol值为welink时，该字段为必填字段，从welink方获取。
  --subscriptions.[N].extension.header.{*}
    optional    string    body    该字段为http header字段，用户可以在字段限制范围内自定义http header，header字段内容以KV对形式存在。当使用主题发送时，已确认的订阅发送消息会携带用户自定义的http header。
    header应满足如下要求：
    key值限定为：包含英文字母([A-Za-z])、数字([0-9])、中划线(-)hyphens，中划线不得作为开头和结尾，不得连续出现。
    K/V不得超过10个
    key需要以字母开头，不能以"x-smn"开头，正确示例:abc,x-abc
    所有K/V长度总和不得超过1024个字符
    key不区分大小写
    key值不可重复
    value值限定为ASCII码，不支持中文或其他Unicode，支持空格
  --subscriptions.[N].extension.keyword
    optional    string    body    该字段为关键字字段。当protocol值为feishu时，这里的keyword字段和sign_secret字段最多选其一。当用户在飞书或钉钉自定义机器人端添加关键字校验的安全策略时，这里的关键字必须是飞书或钉钉页面创建自定义机器人时所填写的关键字之一。
  --subscriptions.[N].extension.robot_code
    optional    string    body    个人钉钉robotCode字段，名称：机器人编码，字符长度限制64个，仅支持字母、数字、中划线(-)、下划线(_)，一般与appKey一致。当订阅协议为dingTalkBot时，该字段必选。
  --subscriptions.[N].extension.sign_secret
    optional    string    body    这是加签密钥字段。当protocol协议为feishu时，这个字段和keyword字段二者最多选其一。密钥配置必须与客户在飞书或钉钉自定义机器人的密钥配置完全一致。例如，如果在飞书端配置了密钥并且没有配置关键字，则在此处填入从飞书获取的密钥字段，如果在飞书端没有配置密钥并且配置了关键字，则不填写该字段。
  --subscriptions.[N].extension.verification_code_enabled
    optional    boolean    body    是否启用验证码，默认为false。当protocol值为sms或callnotify，且该字段值设置为true时，发送订阅确认短信为验证码格式；该字段为false或者不存在时，发送的订阅确认短信为超链接格式。当protocol值为其他协议时，该字段不生效
  --subscriptions.[N].protocol
    optional    string    body    不同协议对应不同的endpoint（接受消息的接入点）。
    目前支持的协议包括：
    
    “email”：邮件传输协议，endpoint为邮箱地址。
    
    “sms”：短信传输协议，endpoint为手机号码。
    
    “functionstage”：FunctionGraph（函数）传输协议，endpoint为一个函数。
    
    “functiongraph”：FunctionGraph（工作流）传输协议，endpoint为由一组函数编排成的工作流。
    
    “http”、“https”：HTTP/HTTPS传输协议，endpoint为URL。
    
    “callnotify”：语音通知传输协议，endpoint为手机号码。
    
    “wechat”：微信群机器人传输协议。
    
    “dingding”：钉钉群机器人传输协议。
    
    “feishu”：飞书群机器人传输协议。
    
    “welink”：welink群机器人传输协议。
  --subscriptions.[N].remark
    optional    string    body    备注。最大支持128字节，约42个中文，必须是UTF-8编码的字符串，否则无法正常显示中文。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SMN AddSubscription --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SMN AddSubscription --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "endpoint": "xxx@example.com",
    "extension": {
      "app_key": "string",
      "app_secret": "string",
      "client_id": "202209081117015156XXXXX",
      "client_secret": "fa7f59b7-6e72-4734-a136-ecb582XXXXX",
      "header": {
        "{*}": "value"
      },
      "keyword": "XXX",
      "robot_code": "string",
      "sign_secret": "XXX-XXXX",
      "verification_code_enabled": true
    },
    "protocol": "email",
    "remark": "运维",
    "subscriptions": [
      {
        "endpoint": "xxx@example.com",
        "extension": {
          "app_key": "string",
          "app_secret": "string",
          "client_id": "202209081117015156XXXXX",
          "client_secret": "fa7f59b7-6e72-4734-a136-ecb582XXXXX",
          "header": {
            "{*}": "value"
          },
          "keyword": "XXX",
          "robot_code": "string",
          "sign_secret": "XXX-XXXX",
          "verification_code_enabled": true
        },
        "protocol": "email",
        "remark": "运维人员A"
      }
    ]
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
hcloud SMN AddSubscription --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  request_id
    string    请求的唯一标识ID。
  subscription_urn
    string    订阅者的唯一资源标识。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "request_id": "6a63a18b8bab40ffb71ebd9cb80d0085",
  "subscription_urn": "urn:smn:regionId:762bdb3251034f268af0e395c53ea09b:test_topic_v1:2e778e84408e44058e6cbc6d3c377837"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "code": "SMN.0167",
  "details": {
    "error_code": "string",
    "error_msg": "string"
  },
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "message": "xxxxxxxx",
  "request_id": "6a63a18b8bab40ffb71ebd9cb80d0085"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

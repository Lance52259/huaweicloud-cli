# CreateSubscriptionUser

添加订阅用户。如果订阅用户的状态为未确认，则会向订阅用户发送一条确认订阅消息。订阅用户点击订阅链接确认订阅后，则订阅用户的状态变更为已确认，同时会向订阅用户发送一条取消订阅消息，便于订阅用户随时可以取消订阅。订阅用户点击取消订阅链接后，则订阅用户的状态变更为已取消，同时会向订阅用户发送一条重新订阅消息，便于订阅用户可以重新订阅。该接口属于全局api，调用时需要进行全局授权，即X-Auth-Token需要传入domain级别的token。

- 云服务：SMNGLOBAL（SMNGLOBAL）
- 接口版本：v2
- 请求方式：`POST /v2/{{domain_id}}/subscription-users`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    租户账号ID。
  --name
    required    string    body    订阅用户名称。
  --callnotify.endpoint
    optional    string    body    终端地址。必须是一个电话号码。
  --callnotify.verification_code_enabled
    optional    boolean    body    是否启用验证码，默认为false。当protocol值为sms或callnotify，且该字段值设置为true时，发送订阅确认短信为验证码格式；该字段为false或者不存在时，发送的订阅确认短信为超链接格式。当protocol值为其他协议时，该字段不生效
  --ding_talk_bot.app_key
    optional    string    body    个人钉钉appKey字段。
  --ding_talk_bot.app_secret
    optional    string    body    个人钉钉appSecret字段。
  --ding_talk_bot.endpoint
    optional    string    body    钉钉企业用户的userId。
  --ding_talk_bot.robot_code
    optional    string    body    个人钉钉robotCode字段。
  --dingding.endpoint
    optional    string    body    终端地址。必须是一个钉钉群机器人的地址。
  --dingding.keyword
    optional    string    body    dingding协议订阅用户的关键字。dingding协议订阅用户必须指定keyword和sign_secret二者之一。当用户在钉钉机器人端添加关键字校验的安全策略时，这里的关键字必须是钉钉端所填写的关键字之一。
  --dingding.sign_secret
    optional    string    body    dingding协议订阅用户的加签密钥字段。dingding协议订阅用户必须指定keyword和sign_secret二者之一。当用户在钉钉机器人端添加关键字校验的安全策略时，这里的关键字必须是钉钉端所填写的关键字之一。
  --email.endpoint
    optional    string    body    终端地址。必须是邮件地址。
  --feishu.endpoint
    optional    string    body    终端地址。必须是一个飞书群机器人的地址。
  --feishu.keyword
    optional    string    body    feishu协议订阅用户的关键字。feishu协议订阅用户必须指定keyword和sign_secret二者之一。当用户在飞书机器人端添加关键字校验的安全策略时，这里的关键字必须是飞书端所填写的关键字之一。
  --feishu.sign_secret
    optional    string    body    feishu协议订阅用户的加签密钥字段。feishu协议订阅用户必须指定keyword和sign_secret二者之一。当用户在飞书机器人端添加关键字校验的安全策略时，这里的关键字必须是飞书端所填写的关键字之一。
  --group.[N]
    optional    array<string>    body    订阅用户分组。每个订阅分组只能包含中英文、数字([0-9])、下划线(_)，下划线不能出现在开始或结尾，下划线不能连续出现，长度为1到32个字符。
  --http.endpoint
    optional    string    body    终端地址。必须以“http://”开头。
  --http.header.{*}
    optional    string    body    http协议订阅用户的自定义请求头。http协议订阅用户可以自定义请求头。
  --https.endpoint
    optional    string    body    终端地址。必须以“https://”开头。
  --https.header.{*}
    optional    string    body    https协议订阅用户的自定义请求头。https协议订阅用户可以自定义请求头。
  --sms.endpoint
    optional    string    body    终端地址。必须是一个电话号码。
  --sms.verification_code_enabled
    optional    boolean    body    是否启用验证码，默认为false。当protocol值为sms或callnotify，且该字段值设置为true时，发送订阅确认短信为验证码格式；该字段为false或者不存在时，发送的订阅确认短信为超链接格式。当protocol值为其他协议时，该字段不生效
  --wechat.endpoint
    optional    string    body    终端地址。必须是一个微信群机器人的地址。
  --welink.client_id
    optional    string    body    welink协议订阅用户的client_id，从Welink方获取。
  --welink.client_secret
    optional    string    body    welink协议订阅用户的client_secret，从Welink方获取。
  --welink.endpoint
    optional    string    body    终端地址。必须是一个welink的群号。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SMNGLOBAL CreateSubscriptionUser --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SMNGLOBAL CreateSubscriptionUser --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "callnotify": {
      "endpoint": "string",
      "verification_code_enabled": true
    },
    "ding_talk_bot": {
      "app_key": "string",
      "app_secret": "string",
      "endpoint": "string",
      "robot_code": "string"
    },
    "dingding": {
      "endpoint": "string",
      "keyword": "keyword1",
      "sign_secret": "wTsXNUPeSDrpYzJBHYevFSWlmCIDiYHkJMYPPWWYUHysCanTlykUxVjJnXXqPhQIXCnZuwVUHQnHgpgx"
    },
    "email": {
      "endpoint": "string"
    },
    "feishu": {
      "endpoint": "string",
      "keyword": "keyword1",
      "sign_secret": "wTsXNUPeSDrpYzJBHYevFSWlmCIDiYHkJMYPPWWYUHysCanTlykUxVjJnXXqPhQIXCnZuwVUHQnHgpgx"
    },
    "group": [
      {}
    ],
    "http": {
      "endpoint": "string",
      "header": {
        "{*}": "value"
      }
    },
    "https": {
      "endpoint": "string",
      "header": {
        "{*}": "value"
      }
    },
    "name": "SubscriptionUserName",
    "sms": {
      "endpoint": "string",
      "verification_code_enabled": true
    },
    "wechat": {
      "endpoint": "string"
    },
    "welink": {
      "client_id": 2.0220908111701517e+22,
      "client_secret": "fa7f59b7-6e72-4734-a136-ecb582jug-123",
      "endpoint": "string"
    }
  },
  "path": {
    "domain_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SMNGLOBAL CreateSubscriptionUser --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  request_id
    string    请求的唯一标识ID。
  id
    string    订阅用户ID。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "id": "e08d1d82a57a4772b353d85445cefd7b",
  "request_id": "4143732b537348ecb69688da56d629c4"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "SMN.00020001",
  "error_msg": "Error",
  "request_id": "47e870bb4c6a4766a5c67d15b639c573"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "SMN.00020001",
  "error_msg": "Error",
  "request_id": "47e870bb4c6a4766a5c67d15b639c573"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "SMN.00020001",
  "error_msg": "Error",
  "request_id": "47e870bb4c6a4766a5c67d15b639c573"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "SMN.00020001",
  "error_msg": "Error",
  "request_id": "47e870bb4c6a4766a5c67d15b639c573"
}
```

## 常见错误码

该云服务暂无内置错误码数据。

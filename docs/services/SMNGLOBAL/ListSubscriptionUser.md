# ListSubscriptionUser

查询订阅用户列表。

- 云服务：SMNGLOBAL（SMNGLOBAL）
- 接口版本：v2
- 请求方式：`GET /v2/{{domain_id}}/subscription-users`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    租户账号ID。
  --group
    optional    string    query    订阅用户分组。该字段支持模糊查询。
  --limit
    optional    integer    query    查询数量限制。取值范围：1~100，取值一般为10，20，50。功能说明：每页返回的资源个数。默认值为100。
  --name
    optional    string    query    订阅用户名称。
  --offset
    optional    integer    query    偏移量。偏移量为一个大于0小于资源总个数的整数，表示查询该偏移量后面的所有的资源，默认值为0。
  --protocol
    optional    string    query    协议。
    http：HTTP终端
    https：HTTPS终端
    sms：短信
    email：邮件
    callnotify: 语音
    wechat: 企业微信机器人
    dingding: 钉钉群机器人
    feishu: 飞书群机器人
    welink: WeLink群机器人
    ding_talk_bot: 个人钉钉协议
  --status
    optional    string    query    订阅用户状态。
    UNCONFIRMED：未确认
    CONFIRMED：已确认
    CANCELLED：已取消
```

## 请求示例

1. 执行 `hcloud SMNGLOBAL ListSubscriptionUser --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SMNGLOBAL ListSubscriptionUser --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "group": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "protocol": "value",
    "status": "value"
  }
}
```

```bash
hcloud SMNGLOBAL ListSubscriptionUser --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求的唯一标识ID。
  count
    integer    订阅用户数量。
  subscription_users.[N].id
    string    订阅用户ID。
  subscription_users.[N].domain_id
    string    租户账号ID。
  subscription_users.[N].name
    string    订阅用户名称。
  subscription_users.[N].status
    string    订阅用户状态。
    UNCONFIRMED：未确认
    CONFIRMED：已确认
    CANCELLED：已取消
  subscription_users.[N].group.[N]
    array<string>    订阅用户分组。
  subscription_users.[N].create_time
    string    创建时间。时间格式为UTC时间，YYYY-MM-DDTHH:MM:SSZ。
  subscription_users.[N].update_time
    string    更新时间。时间格式为UTC时间，YYYY-MM-DDTHH:MM:SSZ。
  subscription_users.[N].http.endpoint
    string    终端地址。
  subscription_users.[N].http.header.{*}
    string    http协议订阅用户的自定义请求头。http协议订阅用户可以自定义请求头。
  subscription_users.[N].https.endpoint
    string    终端地址。
  subscription_users.[N].https.header.{*}
    string    https协议订阅用户的自定义请求头。https协议订阅用户可以自定义请求头。
  subscription_users.[N].sms.endpoint
    string    终端地址。
  subscription_users.[N].sms.verification_code_enabled
    boolean    是否启用验证码发送确认短信，默认为false。
  subscription_users.[N].email.endpoint
    string    终端地址。
  subscription_users.[N].callnotify.endpoint
    string    终端地址。
  subscription_users.[N].callnotify.verification_code_enabled
    boolean    是否启用验证码发送确认短信，默认为false。
  subscription_users.[N].wechat.endpoint
    string    隐去敏感信息的终端地址。
  subscription_users.[N].dingding.endpoint
    string    隐去敏感信息的终端地址。
  subscription_users.[N].dingding.keyword
    string    dingding协议订阅用户的关键字。dingding协议订阅用户必须指定keyword和sign_secret二者之一。当用户在钉钉机器人端添加关键字校验的安全策略时，这里的关键字必须是钉钉端所填写的关键字之一。
  subscription_users.[N].dingding.sign_secret
    string    dingding协议订阅用户的加签密钥字段。dingding协议订阅用户必须指定keyword和sign_secret二者之一。当用户在钉钉机器人端添加关键字校验的安全策略时，这里的关键字必须是钉钉端所填写的关键字之一。
  subscription_users.[N].feishu.endpoint
    string    终端地址。
  subscription_users.[N].feishu.keyword
    string    feishu协议订阅用户的关键字。feishu协议订阅用户必须指定keyword和sign_secret二者之一。当用户在飞书机器人端添加关键字校验的安全策略时，这里的关键字必须是飞书端所填写的关键字之一。
  subscription_users.[N].feishu.sign_secret
    string    feishu协议订阅用户的加签密钥字段。feishu协议订阅用户必须指定keyword和sign_secret二者之一。当用户在飞书机器人端添加关键字校验的安全策略时，这里的关键字必须是飞书端所填写的关键字之一。
  subscription_users.[N].welink.endpoint
    string    终端地址。
  subscription_users.[N].welink.client_id
    string    welink协议订阅用户的client_id，从Welink方获取。
  subscription_users.[N].ding_talk_bot.endpoint
    string    钉钉企业用户的userId。
  subscription_users.[N].ding_talk_bot.robot_code
    string    钉钉创建的机器人编码。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "request_id": "922a1e7af7ad49e5b3ad455306bbddef",
  "subscription_users": [
    {
      "create_time": "2025-01-01T00:00:00Z",
      "domain_id": "f7c690ceb6ef4846b897fde2af08befa",
      "email": {
        "endpoint": "xxx@example.com"
      },
      "group": [
        "test_group1"
      ],
      "id": "e08d1d82a57a4772b353d85445cefd7b",
      "name": "test",
      "status": "UNCONFIRMED",
      "update_time": "2025-01-01T00:00:00Z"
    }
  ]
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

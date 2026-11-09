# CreateSubscriptionUser

This API is used to add a subscriber. If the subscriber is in the **Unconfirmed** status, the system sends a subscription confirmation message to the subscriber. After the subscriber clicks the subscription confirmation link, the subscriber status changes to **Confirmed** and a subscription cancellation message is sent to the subscriber so that the subscriber can cancel the subscription at any time. After the subscriber clicks the link to cancel the subscription, the subscriber status changes to **Cancelled** and a new subscription confirmation message is sent to the subscriber so that the subscriber can subscribe again. This API is a global API. When it is called, global authorization is required, meaning that the X-Auth-Token must be a domain-level token.

- Service: SMNGLOBAL (SMNGLOBAL)
- API Version: v2
- Request: `POST /v2/{{domain_id}}/subscription-users`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Specifies the tenant's account ID.
  --name
    required    string    body    Specifies the subscriber's name.
  --callnotify.endpoint
    optional    string    body    Specifies the endpoint address. The value must be a phone number.
  --callnotify.verification_code_enabled
    optional    boolean    body    Specifies whether to enable verification codes. The default value is **false**. If the value of **protocol** is **sms** or **callnotify** and the value of this parameter is **true**, the SMS message for subscription confirmation is a verification code. If the value of this parameter is **false** or this parameter does not exist, the SMS message for subscription confirmation is a hyperlink. If the value of **protocol** is other protocol, this parameter does not take effect.
  --ding_talk_bot.app_key
    optional    string    body    The **appKey** field of DingTalk.
  --ding_talk_bot.app_secret
    optional    string    body    The **appSecret** field of DingTalk.
  --ding_talk_bot.endpoint
    optional    string    body    The DingTalk enterprise user ID.
  --ding_talk_bot.robot_code
    optional    string    body    The **robotCode** field of DingTalk.
  --dingding.endpoint
    optional    string    body    Specifies the endpoint address. The value must be the address of a DingTalk group robot.
  --dingding.keyword
    optional    string    body    Specifies the keyword customized by the user who subscribes over the DingTalk chatbot. Either **keyword** or **sign_secret** must be specified by such a subscriber. When you add a keyword for security verification on the DingTalk robot, **keyword** must be one of the keywords entered on the DingTalk.
  --dingding.sign_secret
    optional    string    body    Specifies the signature customized by the user who subscribes over the DingTalk chatbot. Either **keyword** or **sign_secret** must be specified by such a subscriber. When you add a keyword for security verification on the DingTalk robot, **keyword** must be one of the keywords entered on the DingTalk.
  --email.endpoint
    optional    string    body    Specifies the endpoint address. The value must be an email address.
  --feishu.endpoint
    optional    string    body    Specifies the endpoint address. The value must be the address of a Lark group robot.
  --feishu.keyword
    optional    string    body    Specifies the keyword of the user who subscribes over the Lark chatbot. Either **keyword** or **sign_secret** must be specified by such a subscriber. When you add a keyword for security verification on the Lark robot, **keyword** must be one of the keywords entered on the Lark.
  --feishu.sign_secret
    optional    string    body    Specifies the signature key field of a user who subscribes over the Lark chatbot. Either **keyword** or **sign_secret** must be specified by such a subscriber. When you add a keyword for security verification on the Lark robot, **keyword** must be one of the keywords entered on the Lark.
  --group.[N]
    optional    array<string>    body    Specifies the subscriber's group. **group** can contain 1 to 32 characters, including only letters, digits, and underscores (_). **group** cannot start or end with an underscore, nor contain consecutive underscores.
  --http.endpoint
    optional    string    body    Specifies the endpoint address. The value must start with **http://**.
  --http.header.{*}
    optional    string    body    Specifies the user-defined request header of the HTTP subscriber.
  --https.endpoint
    optional    string    body    Specifies the endpoint address. The value must start with **https://**.
  --https.header.{*}
    optional    string    body    Specifies the user-defined request header of the HTTPS subscriber.
  --sms.endpoint
    optional    string    body    Specifies the endpoint address. The value must be a phone number.
  --sms.verification_code_enabled
    optional    boolean    body    Specifies whether to enable verification codes. The default value is **false**. If the value of **protocol** is **sms** or **callnotify** and the value of this parameter is **true**, the SMS message for subscription confirmation is a verification code. If the value of this parameter is **false** or this parameter does not exist, the SMS message for subscription confirmation is a hyperlink. If the value of **protocol** is other protocol, this parameter does not take effect.
  --wechat.endpoint
    optional    string    body    Specifies the endpoint address. The value must be the address of a WeChat group robot.
  --welink.client_id
    optional    string    body    Specifies **client_id** of the user who subscribes over the WeLink protocol. Obtain the value of **client_id** from WeLink.
  --welink.client_secret
    optional    string    body    Specifies **client_secret** of the user who subscribes over the WeLink protocol. Obtain the value of **client_secret** from WeLink.
  --welink.endpoint
    optional    string    body    Specifies the endpoint address. It must be a WeLink group number.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SMNGLOBAL CreateSubscriptionUser --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SMNGLOBAL CreateSubscriptionUser --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SMNGLOBAL CreateSubscriptionUser --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  request_id
    string    Specifies the unique request ID.
  id
    string    Specifies the subscriber ID.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "id": "e08d1d82a57a4772b353d85445cefd7b",
  "request_id": "4143732b537348ecb69688da56d629c4"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "SMN.00020001",
  "error_msg": "Error",
  "request_id": "47e870bb4c6a4766a5c67d15b639c573"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "SMN.00020001",
  "error_msg": "Error",
  "request_id": "47e870bb4c6a4766a5c67d15b639c573"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "SMN.00020001",
  "error_msg": "Error",
  "request_id": "47e870bb4c6a4766a5c67d15b639c573"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "SMN.00020001",
  "error_msg": "Error",
  "request_id": "47e870bb4c6a4766a5c67d15b639c573"
}
```

## Common Error Codes

No built-in error code data for this service.

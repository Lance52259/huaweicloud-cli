# ListSubscriptionUser

This API is used to query subscribers.

- Service: SMNGLOBAL (SMNGLOBAL)
- API Version: v2
- Request: `GET /v2/{{domain_id}}/subscription-users`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Specifies the tenant's account ID.
  --group
    optional    string    query    The subscriber's group. Fuzzy search is supported.
  --limit
    optional    integer    query    Specifies the maximum number of records in each query, that is, the number of resources returned on each page. The number ranges from **1** to **100** and is generally **10**, **20**, or **50**. The default number is **100**.
  --name
    optional    string    query    Specifies the subscriber's name.
  --offset
    optional    integer    query    Specifies the offset. If the offset is an integer greater than 0 but less than the number of resources, all resources after this offset will be queried. The default offset is **0**.
  --protocol
    optional    string    query    The subscription protocol.
    **http**: Notifications sent over HTTP
    **https**: Notifications sent over HTTPS
    **sms**: Notifications sent by SMS
    **email**: Notifications sent by email
    **callnotify**: Voice notifications
    **wechat**: Notifications delivered to an enterprise WeChat chatbot
    **dingding**: Notifications delivered to a DingTalk group chatbot
    **feishu**: Notifications delivered to a Lark group chatbot
    **welink**: Notifications delivered to a WeLink group chatbot
    **ding_talk_bot**: Notifications delivered to a DingTalk user
  --status
    optional    string    query    Specifies the subscriber's status. The value can be one of the following:
    **UNCONFIRMED**
    **CONFIRMED**
    **CANCELLED**
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SMNGLOBAL ListSubscriptionUser --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SMNGLOBAL ListSubscriptionUser --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SMNGLOBAL ListSubscriptionUser --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Specifies the unique request ID.
  count
    integer    Specifies the number of subscribers.
  subscription_users.[N].id
    string    Specifies the subscriber ID.
  subscription_users.[N].domain_id
    string    Specifies the tenant's account ID.
  subscription_users.[N].name
    string    Specifies the subscriber's name.
  subscription_users.[N].status
    string    Specifies the subscriber's status. The value can be one of the following:
    **UNCONFIRMED**
    **CONFIRMED**
    **CANCELLED**
  subscription_users.[N].group.[N]
    array<string>    Specifies the subscriber's group.
  subscription_users.[N].create_time
    string    Specifies the creation time. The UTC time is in **YYYY-MM-DDTHH:MM:SSZ** format.
  subscription_users.[N].update_time
    string    Specifies the update time. The UTC time is in **YYYY-MM-DDTHH:MM:SSZ** format.
  subscription_users.[N].http.endpoint
    string    Specifies the endpoint address.
  subscription_users.[N].http.header.{*}
    string    Specifies the user-defined request header of the HTTP subscriber.
  subscription_users.[N].https.endpoint
    string    Specifies the endpoint address.
  subscription_users.[N].https.header.{*}
    string    Specifies the user-defined request header of the HTTPS subscriber.
  subscription_users.[N].sms.endpoint
    string    Specifies the endpoint address.
  subscription_users.[N].sms.verification_code_enabled
    boolean    Specifies whether to enable sending SMS verification codes. The default value is **false**.
  subscription_users.[N].email.endpoint
    string    Specifies the endpoint address.
  subscription_users.[N].callnotify.endpoint
    string    Specifies the endpoint address.
  subscription_users.[N].callnotify.verification_code_enabled
    boolean    Specifies whether to enable sending SMS verification codes. The default value is **false**.
  subscription_users.[N].wechat.endpoint
    string    The endpoint for which sensitive information has been hidden.
  subscription_users.[N].dingding.endpoint
    string    The endpoint for which sensitive information has been hidden.
  subscription_users.[N].dingding.keyword
    string    Specifies the keyword customized by the user who subscribes over the DingTalk chatbot. Either **keyword** or **sign_secret** must be specified by such a subscriber. When you add a keyword for security verification on the DingTalk robot, **keyword** must be one of the keywords entered on the DingTalk.
  subscription_users.[N].dingding.sign_secret
    string    Specifies the signature customized by the user who subscribes over the DingTalk chatbot. Either **keyword** or **sign_secret** must be specified by such a subscriber. When you add a keyword for security verification on the DingTalk robot, **keyword** must be one of the keywords entered on the DingTalk.
  subscription_users.[N].feishu.endpoint
    string    Specifies the endpoint address.
  subscription_users.[N].feishu.keyword
    string    Specifies the keyword of the user who subscribes over the Lark chatbot. Either **keyword** or **sign_secret** must be specified by such a subscriber. When you add a keyword for security verification on the Lark robot, **keyword** must be one of the keywords entered on the Lark.
  subscription_users.[N].feishu.sign_secret
    string    Specifies the signature key field of a user who subscribes over the Lark chatbot. Either **keyword** or **sign_secret** must be specified by such a subscriber. When you add a keyword for security verification on the Lark robot, **keyword** must be one of the keywords entered on the Lark.
  subscription_users.[N].welink.endpoint
    string    Specifies the endpoint address.
  subscription_users.[N].welink.client_id
    string    Specifies **client_id** of the user who subscribes over the WeLink protocol. Obtain the value of **client_id** from WeLink.
  subscription_users.[N].ding_talk_bot.endpoint
    string    The DingTalk enterprise user ID.
  subscription_users.[N].ding_talk_bot.robot_code
    string    The code of the DingTalk chatbot.
```

## Output Examples

### Successful response example (HTTP 200)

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

# AddSubscription

This API is used to add a subscription to a specified topic. If the status of the subscription is unconfirmed, a confirmation message is sent to the subscriber. After confirming the subscription, the subscriber can receive notification messages published to the topic. By default, 10,000 subscriptions can be added to a topic. However, in rare high-concurrency scenarios, extra subscriptions may be added successfully. The API is idempotent. If the added subscription already exists, a successful result and status code 200 are returned. Otherwise, the status code is 201.

- Service: SMN (SMN)
- API Version: v2
- Request: `POST /v2/{{project_id}}/notifications/topics/{{topic_urn}}/subscriptions`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --topic_urn
    required    string    path    Specifies the resource identifier of the topic, which is unique. To obtain the resource identifier, see [Querying Topics](smn_api_51004.xml).
  --endpoint
    required    string    body    Note:
    
    For an HTTP protocol, the endpoint must start with **http://** and be a public IPv4 address, IPv6 address, or domain name. It cannot be a private network IP address, including but not limited to a private IPv4 address, local IPv6 address, or loopback address. Ensure that the IP address can be accessed through a public network route. If not, the IP address may be unreachable due to firewall, NAT Gateway, or DNS configurations.
    
    For an HTTPS protocol, the endpoint must start with **https://** and be a public IPv4 address, IPv6 address, or domain name. It cannot be a private network IP address, including but not limited to a private IPv4 address, local IPv6 address, or loopback address. Ensure that the IP address can be accessed through a public network route. If not, the IP address may be unreachable due to firewall, NAT Gateway, or DNS configurations.
    
    For an email protocol, the endpoint must be an email address.
    
    For an SMS protocol, the endpoint must be a phone number.
    
    For a FunctionStage protocol, the endpoint must be a function.
    
    For a FunctionGraph protocol, the endpoint must be a function flow.
    
    For a callnotify protocol, the endpoint must be a phone number.
    
    For a DingTalk chatbot protocol, the endpoint must be an IP address of a custom DingTalk group chatbot or **openConversationId** of a group to which an enterprise DingTalk chatbot is added. When you add **openConversationId**, do not start the endpoint with **http://** or **https://**.
    
    For a WeChat protocol, the endpoint must be an IP address of a WeChat group chatbot.
    
    For a feishu protocol, the endpoint must be an IP address of a Lark group chatbot.
    
    For a WeLink protocol, the endpoint must be a WeLink group number.
    
    For a dingTalkBot protocol, the endpoint must be a DingTalk enterprise user ID.
  --protocol
    required    string    body    Subscription protocol. (Different protocols indicate different types of endpoints to receive messages.)
    The following protocols are supported:
    
    **email**: The endpoints are email addresses.
    
    **sms**: SMS transmission protocol. The endpoints are phone numbers.
    
    **functionstage**: FunctionGraph(function) transmission protocol. The endpoints are functions.
    
    **functiongraph**: FunctionGraph(workflow) transmission protocol. The endpoints are FunctionGraph workflows orchestrated by the FunctionGraph function.
    
    **http** and **https**: The endpoints are URLs.
    
    **callnotify**: Voice notification protocol. The endpoints are phone numbers.
    
    **wechat**: WeCom group chatbot transmission protocol.
    
    **dingding**: DingTalk group chatbot transmission protocol.
    
    **feishu**: Lark group chatbot transmission protocol.
    
    **welink**: WeLink group chatbot transmission protocol.
    
    **dingTalkBot**: DingTalk transmission protocol.
  --extension.app_key
    optional    string    body    The **appKey** field of DingTalk can contain a maximum of 64 characters. Only letters, digits, hyphens (-), and underscores (_) are allowed. This parameter is mandatory when the protocol is set to **dingTalkBot**.
  --extension.app_secret
    optional    string    body    The **appSecret** field of DingTalk can contain a maximum of 128 characters. Only letters, digits, hyphens (-), and underscores (_) are allowed. This parameter is mandatory when the protocol is set to **dingTalkBot**.
  --extension.client_id
    optional    string    body    Specifies the application ID. This field is mandatory when you set **protocol** to **welink**. Obtain the value from WeLink.
  --extension.client_secret
    optional    string    body    Specifies the application secret. This field is mandatory when you set **protocol** to **welink**. Obtain the value from WeLink.
  --extension.header.{*}
    optional    string    body    This is an HTTP header field, which can be customized within the defined restrictions. The field content is represented in key/value pairs. When a topic is used to send messages, confirmed subscription messages carry the user-defined HTTP header.
    The header must meet the following requirements:
    **key** can contain only letters, digits, and hyphens (-). A hyphen cannot be used consecutively or at the beginning or end of a key.
    A maximum of 10 key/value pairs are allowed.
    **key** must start with a letter and cannot start with **x-smn**. Examples: **abc** or **x-abc**
    The total length of all key/value pairs cannot exceed 1,024 characters.
    **key** is case insensitive.
    **key** must be unique.
    **value** can contain only ASCII characters and spaces. Other Unicode characters are not allowed.
  --extension.keyword
    optional    string    body    A keyword field. When you set **protocol** to **feishu**, you must set either **keyword** or **sign_secret**. When you add a keyword for security verification on a custom Lark or DingTalk chatbot, the keyword must be one of the keywords entered when you create a custom robot on the Lark or DingTalk page.
  --extension.robot_code
    optional    string    body    The **robotCode** field of DingTalk can contain a maximum of 64 characters. Only letters, digits, hyphens (-), and underscores (_) are allowed. Generally, the value is the same as that of **appKey**. This parameter is mandatory when the protocol is set to **dingTalkBot**.
  --extension.sign_secret
    optional    string    body    A signing key. When you set **protocol** to **feishu**, you must set either this parameter or **keyword**. The value of this parameter must be the same as that you specified when creating a custom robot on the Lark or DingTalk page. For example, if you have configured a key but not a keyword on the Lark side, set this parameter to the key obtained from Lark. If you have configured a keyword but not a key on the Lark side, leave this parameter empty.
  --extension.verification_code_enabled
    optional    boolean    body    Specifies whether to enable verification codes. The default value is **false**. If the value of **protocol** is **sms** or **callnotify** and the value of this parameter is **true**, the SMS message for subscription confirmation is a verification code. If the value of this parameter is **false** or this parameter does not exist, the SMS message for subscription confirmation is a hyperlink. If the value of **protocol** is other protocol, this parameter does not take effect.
  --remark
    optional    string    body    Specifies the remarks. The remarks must be UTF-8-coded and can contain up to 128 bytes.
  --subscriptions.[N].endpoint
    optional    string    body    Note:
    
    If you use the HTTP protocol, start the endpoint with **http://**.
    
    If you use the HTTPS protocol, start the endpoint with **https://**.
    
    If you use the email protocol, enter an email address.
    
    If you use the SMS protocol, enter a phone number.
    
    If you use the FunctionGraph (function) protocol, enter a function.
    
    If you use the FunctionGraph (workflow) protocol, enter a workflow.
    
    If you use the voice notification protocol, enter a phone number.
    
    If you use the DingTalk chatbot protocol, enter the webhook URL of a custom DingTalk group chatbot or **openConversationId** of a group to which an enterprise DingTalk chatbot is added. When you add **openConversationId**, do not start the endpoint with **http://** or **https://**.
    
    If you use the **wechat** protocol, enter the webhook URL of a WeCom group chatbot.
    
    If you use the**feishu** protocol, enter the webhook URL of a Lark group chatbot.
    
    If you use the **welink** protocol, enter a WeLink group number.
  --subscriptions.[N].extension.app_key
    optional    string    body    The **appKey** field of DingTalk can contain a maximum of 64 characters. Only letters, digits, hyphens (-), and underscores (_) are allowed. This parameter is mandatory when the protocol is set to **dingTalkBot**.
  --subscriptions.[N].extension.app_secret
    optional    string    body    The **appSecret** field of DingTalk can contain a maximum of 128 characters. Only letters, digits, hyphens (-), and underscores (_) are allowed. This parameter is mandatory when the protocol is set to **dingTalkBot**.
  --subscriptions.[N].extension.client_id
    optional    string    body    Specifies the application ID. This field is mandatory when you set **protocol** to **welink**. Obtain the value from WeLink.
  --subscriptions.[N].extension.client_secret
    optional    string    body    Specifies the application secret. This field is mandatory when you set **protocol** to **welink**. Obtain the value from WeLink.
  --subscriptions.[N].extension.header.{*}
    optional    string    body    This is an HTTP header field, which can be customized within the defined restrictions. The field content is represented in key/value pairs. When a topic is used to send messages, confirmed subscription messages carry the user-defined HTTP header.
    The header must meet the following requirements:
    **key** can contain only letters, digits, and hyphens (-). A hyphen cannot be used consecutively or at the beginning or end of a key.
    A maximum of 10 key/value pairs are allowed.
    **key** must start with a letter and cannot start with **x-smn**. Examples: **abc** or **x-abc**
    The total length of all key/value pairs cannot exceed 1,024 characters.
    **key** is case insensitive.
    **key** must be unique.
    **value** can contain only ASCII characters and spaces. Other Unicode characters are not allowed.
  --subscriptions.[N].extension.keyword
    optional    string    body    A keyword field. When you set **protocol** to **feishu**, you must set either **keyword** or **sign_secret**. When you add a keyword for security verification on a custom Lark or DingTalk chatbot, the keyword must be one of the keywords entered when you create a custom robot on the Lark or DingTalk page.
  --subscriptions.[N].extension.robot_code
    optional    string    body    The **robotCode** field of DingTalk can contain a maximum of 64 characters. Only letters, digits, hyphens (-), and underscores (_) are allowed. Generally, the value is the same as that of **appKey**. This parameter is mandatory when the protocol is set to **dingTalkBot**.
  --subscriptions.[N].extension.sign_secret
    optional    string    body    A signing key. When you set **protocol** to **feishu**, you must set either this parameter or **keyword**. The value of this parameter must be the same as that you specified when creating a custom robot on the Lark or DingTalk page. For example, if you have configured a key but not a keyword on the Lark side, set this parameter to the key obtained from Lark. If you have configured a keyword but not a key on the Lark side, leave this parameter empty.
  --subscriptions.[N].extension.verification_code_enabled
    optional    boolean    body    Specifies whether to enable verification codes. The default value is **false**. If the value of **protocol** is **sms** or **callnotify** and the value of this parameter is **true**, the SMS message for subscription confirmation is a verification code. If the value of this parameter is **false** or this parameter does not exist, the SMS message for subscription confirmation is a hyperlink. If the value of **protocol** is other protocol, this parameter does not take effect.
  --subscriptions.[N].protocol
    optional    string    body    Subscription protocol. (Different protocols indicate different types of endpoints to receive messages.)
    The following protocols are supported:
    
    **email**: The endpoints are email addresses.
    
    **sms**: SMS transmission protocol. The endpoints are phone numbers.
    
    **functionstage**: FunctionGraph(function) transmission protocol. The endpoints are functions.
    
    **functiongraph**: FunctionGraph(workflow) transmission protocol. The endpoints are FunctionGraph workflows orchestrated by the FunctionGraph function.
    
    **http** and **https**: The endpoints are URLs.
    
    **callnotify**: Voice notification protocol. The endpoints are phone numbers.
    
    **wechat**: WeCom group chatbot transmission protocol.
    
    **dingding**: DingTalk group chatbot transmission protocol.
    
    **feishu**: Lark group chatbot transmission protocol.
    
    **welink**: WeLink group chatbot transmission protocol.
  --subscriptions.[N].remark
    optional    string    body    Remarks. The remarks must be UTF-8-coded and can contain up to 128 bytes.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SMN AddSubscription --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SMN AddSubscription --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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
    "remark": "O\u0026M",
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
        "remark": "O\u0026M engineer A."
      }
    ]
  },
  "path": {
    "project_id": "value",
    "topic_urn": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SMN AddSubscription --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  request_id
    string    Specifies the request ID, which is unique.
  subscription_urn
    string    Specifies the resource identifier of a subscription, which is unique.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "request_id": "6a63a18b8bab40ffb71ebd9cb80d0085",
  "subscription_urn": "urn:smn:regionId:762bdb3251034f268af0e395c53ea09b:test_topic_v1:2e778e84408e44058e6cbc6d3c377837"
}
```
### Error response example (HTTP 403)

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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

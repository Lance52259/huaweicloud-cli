# PublishMessage

This API is used to send messages to all subscription endpoints of a topic. After a message ID is returned, the message has been saved and is to be pushed to the subscribers of the topic. To send messages to subscribers successfully, ensure that your message content complies with local laws and regulations.
Three message formats are supported:

message

message_structure

message_template_name

If three formats are specified at the same time, they will be applied in the following sequence:
**message_structure** > **message_template_name** > **message**
If a KMS key has been bound to the topic, before publishing messages, create an agency named **smn_kms_agency** on IAM and assign resource operation permissions to SMN. When publishing messages, SMN uses this agency to create and decrypt data keys.

- Service: SMN (SMN)
- API Version: v2
- Request: `POST /v2/{{project_id}}/notifications/topics/{{topic_urn}}/publish`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --topic_urn
    required    string    path    Specifies the resource identifier of the topic, which is unique. To obtain the resource identifier, see [Querying Topics](smn_api_51004.xml).
  --locale
    optional    string    body    Language of the additional system content in messages sent by SMN. If this parameter is not specified, language settings for the account are used. The value is the language supported by the site, for example, zh-cn or en-us.
  --message
    optional    string    body    Message content. The message content must be UTF-8-coded and can be no more than 256 KB. If the endpoint is a phone number, the maximum length of an SMS message is 490 characters, or the message may be intercepted. The SMS message cannot contain square brackets ([]).Note:The message sending modes inclue **message**, **message_structure**, and **message_template_name**.Set at least one of them. If you set all of them, they take effect in the following sequence:**message_structure** > **message_template_name** > **message**
  --message_attributes.[N].name
    optional    string    body    Specifies the attribute name. An attribute name can contain 1 to 32 characters, including only lowercase letters, digits, and underscores (\_). An underscore cannot be used consecutively or at the beginning or end of an attribute name.
  --message_attributes.[N].type
    optional    string    body    Specifies the attribute type. The value can be one of the following:
    **STRING**
    **STRING_ARRAY**
    **PROTOCOL**
  --message_attributes.[N].value
    optional    object    body    Specifies the attribute value.
    When you set **type** to **STRING**, **value** can contain 1 to 32 characters, including only letters, digits, and underscores (\_).
    When you set **type** to **STRING_ARRAY**, **value** is an array containing 1 to 10 strings. Each string in the array must be unique. Each string in the array must contain 1 to 32 characters, including only letters, digits, and underscores (_).
    When you set **type** to **PROTOCOL**, **value** is a string array of supported protocol types.
  --message_structure
    optional    string    body    Message structure, which is a JSON string. The options are **email**, **sms**, **http**, **https**, **functiongraph**, **functionstage**, **dingding**, **wechat**, **feishu**, **welink**,**welinkRed**, and **dingTalkBot**. The **default** protocol is mandatory. If the system fails to match any other protocols, the message using the **default** protocol is sent.- The **msgType** field must be specified for messages of the DingTalk chatbot, WeCom chatbot, Lark chatbot, dingTalkBot, or WeLink protocol. The value of **msgType** can be **text** or **markdown** for the DingTalk, WeCom, or Lark chatbot protocol, and the value can only be **text** for WeLink.- For details about the message length limit for the WeCom chatbot, see the official documentation.- For the DingTalk chatbot protocol, SMN supports the @ group member function through the **at** field. When you need to @ group members, set **isAtAll** to **true**. You can enter the phone numbers of group members you want to @ for the **atMobiles** field or enter the DingTalk user IDs of group members you want to @ for the **atUserIds** field. When you use the **atMobiles** or **atUserIds** field, add **@** before each phone number or user ID in the message content. For details about the display effect, see the official DingTalk documentation. A DingTalk group chatbot message cannot exceed 20,000 bytes. For details, see the official DingTalk documentation.- In the Lark chatbot protocol, the title background color of markdown messages can be customized via the **color** field. For details about the supported **color** fields, see the official documentation. A Lark group chatbot message cannot exceed 30 KB. For details, see the official Lark documentation.- For details about the message length limit for dingTalkBot messages, see the official documentation.Note:The message sending modes include **message**, **message_structure**, and **message_template_name**.Set at least one of them. If you set all of them, they will be applied in the following sequence:**message_structure** > **message_template_name** > **message**
  --message_template_name
    optional    string    body    Message template name. To obtain the name, see [Querying Message Templates] (ListMessageTemplates.xml).Note:The message sending modes inclue **message**, **message_structure**, and **message_template_name**.Set at least one of them. If you set all of them, they take effect in the following sequence:**message_structure** > **message_template_name** > **message**
  --subject
    optional    string    body    Specifies the message subject, which is used as the email subject when you publish email messages. The length of the subject cannot exceed 512 bytes.
  --tags.{*}
    optional    string    body    Specifies the dictionary consisting of variable parameters and values. The value cannot be left blank. This parameter is mandatory when you use a message template to publish messages. The key in the dictionary is the parameter name in the message template and contains a maximum of 21 characters. The value in the dictionary is the value after the key in the message template is replaced. The value cannot exceed 1 KB.
  --time_to_live
    optional    string    body    Specifies the maximum retention period of a message in SMN. After the retention period expires, SMN does not send this message. Unit: second Default value: 3600s (one hour) The retention period must be a positive integer less than or equal to 86,400 (3600 x 24).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SMN PublishMessage --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SMN PublishMessage --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SMN PublishMessage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Specifies the request ID, which is unique.
  message_id
    string    Specifies the message ID, which is unique.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "message_id": "bf94b63a5dfb475994d3ac34664e24f2",
  "request_id": "6a63a18b8bab40ffb71ebd9cb80d0085"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

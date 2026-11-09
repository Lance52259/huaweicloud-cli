# UpdateResourceGroupAssociationAlarmTemplate

This API is used to submit an asynchronous task for batch associating a resource group with custom alarm templates. These tasks create or replace existing alarm rules. Each user can create up to 100 asynchronous tasks in the pending state. Each resource group allows only one pending task.

- Service: CES (CES)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/resource-groups/{{group_id}}/alarm-templates/async-association`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --group_id
    required    string    path    **Definition**
    Resource group ID.
    **Constraints**
    N/A
    **Range**
    The value starts with **rg** and is followed by 22 characters of letters, digits, or a combination of both.
    **Default Value**
    N/A
  --notification_enabled
    required    boolean    body    **Definition**
    Whether to enable alarm notifications. If **notification_enabled** is set to **true**, you must specify either **alarm_notifications** or **ok_notifications**.
    **Constraints**
    N/A
    **Range**
    A boolean value, which can be:
    - **true**: enabled.
    - **false**: disabled.
    **Default Value**
    true
  --template_ids.[N]
    required    array<string>    body    **Definition**
    Alarm template ID.
    **Constraints**
    N/A
    **Range**
    The value starts with **at** and can contain letters and digits. It can contain 2 to 64 characters.
    **Default Value**
    N/A
  --alarm_notifications.[N].notification_list.[N]
    optional    array<string>    body    **Definition**
    URN of the SMN topic linked to a notification group or recipient.
    **Constraints**
    N/A
    **Range**
    The value can only contain letters, digits, hyphens (-), underscores (_), and colons (:).
    **Default Value**
    N/A
  --alarm_notifications.[N].type
    optional    string    body    **Definition**
    Notification type.
    **Constraints**
    N/A
    **Range**
    The value can be:
    - **notification**: notification groups or topic subscriptions
    - **contact**: cloud account contacts
    - **contactGroup**: notification groups (deprecated)
    - **autoscaling**: AS notifications. This value is used only for AS.
    - **groupwatch**: deprecated
    - **ecsRecovery**: deprecated
    - **iecAction**: deprecated
    **Default Value**
    N/A
  --effective_timezone
    optional    string    body    **Definition**
    Time zone, for example, **GMT-08:00**, **GMT+08:00**, or **GMT+0:00**.
    **Constraints**
    N/A
    **Range**
    1 to 16 characters
    **Default Value**
    N/A
  --enterprise_project_id
    optional    string    body    **Definition**
    Enterprise project ID.
    **Constraints**
    N/A
    **Range**
    The value can only contain lowercase letters, digits, and hyphens (-). **0** indicates the ID of the default enterprise project.
    **Default Value**
    N/A
  --notice_type_notification_template_list.[N].alarm_notification_template_id
    optional    string    body    **Definition**
    Notification template ID.
    **Constraints**
    N/A
    **Range**
    3 to 64 characters.
    **Default Value**
    N/A
  --notice_type_notification_template_list.[N].alarm_notification_template_name
    optional    string    body    **Definition**
    Notification template name.
    **Constraints**
    N/A
    **Range**
    1 to 200 characters.
    **Default Value**
    N/A
  --notice_type_notification_template_list.[N].notice_type
    optional    string    body    Notification type. The value can be **sms**, **email**, **http(s)**, **smn**, **welink**, **dingding** (DingTalk), **wechat** (WeChat), **feishu** (Lark), or **wecomgroup** (WeCom).
  --notification_begin_time
    optional    string    body    **Definition**
    Time when alarm notifications were enabled. Example: **00:00**
    **Constraints**
    N/A
    **Range**
    The value allows 1 to 64 characters and can only contain digits and colons (:).
    **Default Value**
    N/A
  --notification_end_time
    optional    string    body    **Definition**
    Time when alarm notifications were disabled. Example: **08:00**
    **Constraints**
    N/A
    **Range**
    The value allows 1 to 64 characters and can only contain digits and colons (:).
    **Default Value**
    N/A
  --notification_manner
    optional    string    body    **Definition**
    Notification method.
    **Constraints**
    N/A
    **Range**
    The value can be: The value can be:
    - **NOTIFICATION_GROUP**: notification groups.
    - **TOPIC_SUBSCRIPTION**: topic subscriptions.
    - **NOTIFICATION_POLICY**: notification policies.
    **Default Value**
    N/A
  --notification_policy_ids.[N]
    optional    array<string>    body    **Definition**
    Notification policy ID.
    **Constraints**
    N/A
    **Range**
    0 to 64 characters.
    **Default Value**
    N/A
  --ok_notifications.[N].notification_list.[N]
    optional    array<string>    body    **Definition**
    URN of the SMN topic linked to a notification group or recipient.
    **Constraints**
    N/A
    **Range**
    The value can only contain letters, digits, hyphens (-), underscores (_), and colons (:).
    **Default Value**
    N/A
  --ok_notifications.[N].type
    optional    string    body    **Definition**
    Notification type.
    **Constraints**
    N/A
    **Range**
    The value can be:
    - **notification**: notification groups or topic subscriptions
    - **contact**: cloud account contacts
    - **contactGroup**: notification groups (deprecated)
    - **autoscaling**: AS notifications. This value is used only for AS.
    - **groupwatch**: deprecated
    - **ecsRecovery**: deprecated
    - **iecAction**: deprecated
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CES UpdateResourceGroupAssociationAlarmTemplate/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CES UpdateResourceGroupAssociationAlarmTemplate/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "alarm_notifications": [
      {
        "notification_list": [
          {}
        ],
        "type": "notification"
      }
    ],
    "effective_timezone": "GMT-08:00",
    "enterprise_project_id": "a9d919b7-0456-4bb8-b470-6a23b64f4f7e",
    "notice_type_notification_template_list": [
      {
        "alarm_notification_template_id": "string",
        "alarm_notification_template_name": "string",
        "notice_type": "sms"
      }
    ],
    "notification_begin_time": "00:00",
    "notification_enabled": true,
    "notification_end_time": "23:59",
    "notification_manner": "NOTIFICATION_GROUP",
    "notification_policy_ids": [
      {}
    ],
    "ok_notifications": [
      {
        "notification_list": [
          {}
        ],
        "type": "notification"
      }
    ],
    "template_ids": [
      {}
    ]
  },
  "path": {
    "group_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CES UpdateResourceGroupAssociationAlarmTemplate/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  group_id
    string    **Definition**
    Resource group ID.
    **Range**
    The value starts with **rg** and is followed by 22 characters of letters, digits, or a combination of both.
  template_ids.[N]
    array<string>    **Definition**
    Alarm template ID.
    **Range**
    The value starts with **at** and allows 2 to 64 characters. It can contain letters and digits.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "group_id": "rg1619578505263QkW3b66yo",
  "template_ids": [
    "at1628592157541dB1klWgY6",
    "at1625452115254dB1kllll3"
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "ces.0001",
  "error_msg": "the request format is invalid",
  "request_id": "txnEntry-DESKTOP-4LPFH08.txnId-466541d0-f1a6-429b-b747-98d4991671c1.ts-1637909316688.c-95"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "ces.0001",
  "error_msg": "the request format is invalid",
  "request_id": "txnEntry-DESKTOP-4LPFH08.txnId-466541d0-f1a6-429b-b747-98d4991671c1.ts-1637909316688.c-95"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "ces.0001",
  "error_msg": "the request format is invalid",
  "request_id": "txnEntry-DESKTOP-4LPFH08.txnId-466541d0-f1a6-429b-b747-98d4991671c1.ts-1637909316688.c-95"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "ces.0001",
  "error_msg": "the request format is invalid",
  "request_id": "txnEntry-DESKTOP-4LPFH08.txnId-466541d0-f1a6-429b-b747-98d4991671c1.ts-1637909316688.c-95"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "ces.0001",
  "error_msg": "the request format is invalid",
  "request_id": "txnEntry-DESKTOP-4LPFH08.txnId-466541d0-f1a6-429b-b747-98d4991671c1.ts-1637909316688.c-95"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

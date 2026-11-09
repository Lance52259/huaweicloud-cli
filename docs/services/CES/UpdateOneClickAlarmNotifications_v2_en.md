# UpdateOneClickAlarmNotifications

This API is used to batch modify alarm notifications in alarm rules for one service that has one-click monitoring enabled.

- Service: CES (CES)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/one-click-alarms/{{one_click_alarm_id}}/notifications`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --one_click_alarm_id
    required    string    path    **Definition**
    One-click monitoring ID for a service.
    **Constraints**
    N/A
    **Range**
    1 to 64 characters. The value can contain only letters and digits.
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
    The value can be:
    - **NOTIFICATION_GROUP**: notification groups
    - **TOPIC_SUBSCRIPTION**: topic subscriptions
    - **NOTIFICATION_POLICY**: notification policies
    **Default Value**
    N/A
  --notification_policy_ids.[N]
    optional    array<string>    body    **Definition**
    Notification policy ID.
    **Constraints**
    N/A
    **Range**
    2 to 64 characters. Only letters, digits, and hyphens (-) are allowed.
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

Run `hcloud CES UpdateOneClickAlarmNotifications/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CES UpdateOneClickAlarmNotifications/v2 --skeleton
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
    ]
  },
  "path": {
    "one_click_alarm_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CES UpdateOneClickAlarmNotifications/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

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

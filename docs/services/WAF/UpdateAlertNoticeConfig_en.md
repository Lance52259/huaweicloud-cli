# UpdateAlertNoticeConfig

This API is used to update alarm notification configuration.

- Service: WAF (WAF)
- API Version: v1
- Request: `PUT /v2/{{project_id}}/waf/alert/{{alert_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    required    string    header    zh-cn/en-us
  --alert_id
    required    string    path    Alarm notification ID.
  --name
    required    string    body    Alarm notification name.
  --notice_class
    required    string    body    Notification type.
     - **threat_alert_notice**: protection event
     - **cert_alert_notice**: certificate expiration
  --topic_urn
    required    string    body    URN of the topic. You can call the **CloudLogService** API to query all SMN topics and check the URN for the corresponding topic in the **topic_urn** field in the response body.
  --enabled
    optional    boolean    body    Whether to enable this feature.
    - **false**: disabled
    - **true**: enabled.
  --is_all_enterprise_project
    optional    boolean    body    Whether all enterprise projects are included.
  --locale
    optional    string    body    Language.
     - **zh-cn**: Chinese
    - **en-us**
  --nearly_expired_time
    optional    integer    body    Advance notification period, in days. This parameter is mandatory when the notification type is certificate expiration.
  --sendfreq
    optional    integer    body    Interval, in minutes. When the notification type is attack event, this parameter specifies the interval at which an alarm notification is sent if the number of attacks reaches or exceeds the threshold. The value can be **5**, **15**, **30**, **60**, **120**, **360**, **720**, or **1440**. When the notification type is certificate expiration, this parameter specifies the interval at which an alarm notification is sent. The value can be **1440** or **10080**, in minutes.
  --threat.[N]
    optional    array<string>    body    Event type.
  --times
    optional    integer    body    This parameter is mandatory when the notification type is set to protection event. WAF will report a notification when the number of attacks reaches the configured threshold.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WAF UpdateAlertNoticeConfig --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF UpdateAlertNoticeConfig --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "enabled": true,
    "is_all_enterprise_project": true,
    "locale": "string",
    "name": "string",
    "nearly_expired_time": 0,
    "notice_class": "string",
    "sendfreq": 0,
    "threat": [
      {}
    ],
    "times": 0,
    "topic_urn": "string"
  },
  "path": {
    "alert_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WAF UpdateAlertNoticeConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    ID
  name
    string    Alarm notification name.
  enabled
    boolean    Whether to enable this function
     - **false**: It is disabled for WAF.
     - **true**: Enable
  topic_urn
    string    Theme.
  sendfreq
    integer    Interval, in minute. When the notification type is event, an alarm notification is sent when the number of attacks within the given interval is greater than or equal to the threshold. The value can be **5**, **15**, **30**, **60**, **120**, **360**, **720**, or **1440**. When the notification type is certificate expiration, an alarm notification is sent once within the given interval. The supported values are 1440 and 10,080 (unit: minute).
  locale
    string    Languages
  times
    integer    This parameter is mandatory when notification type is event-based. A notification alarm is sent when the number of attacks reaches the configured threshold.
  threat.[N]
    array<string>    Event type.
  prefer_html
    boolean    This parameter is reserved and can be ignored.
  notice_class
    string    Alarm type.
  nearly_expired_time
    integer    Advance notification days.
  is_all_enterprise_project
    boolean    Whether all enterprise projects are involved.
  enterprise_project_id
    string    Enterprise project ID.
  update_time
    integer    Update time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "enabled": true,
  "enterprise_project_id": "0",
  "id": "7a19ee86a7dc43f0b12093decb795096",
  "is_all_enterprise_project": true,
  "locale": "zh-cn",
  "name": "demo",
  "nearly_expired_time": 60,
  "notice_class": "cert_alert_notice",
  "prefer_html": false,
  "sendfreq": 10080,
  "threat": [],
  "times": 1,
  "topic_urn": "urn:smn:cn-north-7:550500b49078408682d0d4f7d923f3e1:ces_zyh_test"
}
```
### Error response example (HTTP 400)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

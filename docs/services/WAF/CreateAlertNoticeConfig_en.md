# CreateAlertNoticeConfig

This API is used to configure alarm notifications.

- Service: WAF (WAF)
- API Version: v1
- Request: `POST /v2/{{project_id}}/waf/alert`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    required    string    header    **Definition**
    Language. The default value is **en-us**. **zh-cn**: Chinese; **en-us**: English.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    zh-cn
  --Content-Type
    required    string    query    **Definition**
    Content type.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    application/json;charset=utf8
  --enterpriseProjectId
    required    string    query    **Definition**
    Obtain the enterprise project ID by calling the **ListEnterpriseProject** API of Enterprise Project Management Service (EPS). To obtain the resource details in all enterprise projects of a user, set this parameter to **all_granted_eps**.
    **Constraints**
    N/A
    **Range**
     - **0**: the default enterprise project.
     - **all_granted_eps**: all enterprise projects.
     - *A specific enterprise project ID*: Enter a maximum of 36 characters.
    
    **Default Value**
    0
  --enabled
    required    boolean    body    **Definition**
    Function status. **true**: The current configuration is enabled. **false**: The current configuration is disabled.
    **Constraints**
    N/A
    **Range**
    - true
    - **false**
    
    **Default Value**
    true
  --is_all_enterprise_project
    required    boolean    body    **Definition**
    Whether the alarm configuration is applicable to all enterprise projects.
    **Constraints**
    N/A
    **Range**
    - true
    - **false**
    
    **Default Value**
    true
  --local
    required    string    body    **Definition**
    Region, which specifies the language or region-related configuration of alarm notifications.
    **Constraints**
    N/A
    **Range**
    - **zh-cn**
    - **en-us**
    
    **Default Value**
    N/A
  --name
    required    string    body    **Definition**
    Alarm name, which is used to identify the name of the alarm notification configuration.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --notice_class
    required    string    body    **Definition**
    Alarm type, which is used to distinguish alarms in different scenarios, such as protection rule triggering and resource exceptions.
    **Constraints**
    N/A
    **Range**
    - **threat_alert_notice**: threat alarm notifications
    - **cert_alert_notice**: certificate alarm notifications
    - **rule_alert_notice**: rule alarm notifications
    - **cname_ip_alert_notice**: domain name/IP address alarm notifications
    
    **Default Value**
    N/A
  --prefer_html
    required    boolean    body    **Definition**
    Reserved parameter. The default value is **false**.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    - **false**
  --topic_urn
    required    string    body    **Definition**
    Notification template, which is associated with the SMN topic URN used to send alarm notifications. You can obtain the URN from the SMN service.
    To query the available topics, you can call the **CloudLogService** API used for querying SMN topics and find the topics in the **topic_urn** field in the response body.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --description
    optional    string    body    **Definition**
    Description of the alarm notification configuration.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --nearly_expired_time
    optional    integer    body    **Definition**
    Number of days in advance for expiration notifications.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --rule_type.[N]
    optional    array<string>    body    **Definition**
    Rule type for which an alarm will be generated. **all** indicates all rule types.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    all
  --sendfreq
    optional    integer    body    **Definition**
    Interval, in minutes. When the notification type is attack event, this parameter specifies the interval at which an alarm notification is sent if the number of attacks reaches or exceeds the threshold. The value can be **5**, **15**, **30**, **60**, **120**, **360**, **720**, or **1440**. When the notification type is certificate expiration, this parameter specifies the interval at which an alarm notification is sent. The value can be **1440** or **10080** (unit: minute).
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --threat.[N]
    optional    array<string>    body    **Definition**
    Threat type range for which an alarm will be generated. For example, **all** indicates all threats.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    all
  --times
    optional    integer    body    **Definition**
    This parameter is mandatory when the notification type is set to protection event. WAF will report a notification when the number of attacks reaches the configured threshold.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WAF CreateAlertNoticeConfig --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF CreateAlertNoticeConfig --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "description": "string",
    "enabled": true,
    "is_all_enterprise_project": true,
    "local": "string",
    "name": "string",
    "nearly_expired_time": 0,
    "notice_class": "string",
    "prefer_html": true,
    "rule_type": [
      {}
    ],
    "sendfreq": 0,
    "threat": [
      {}
    ],
    "times": 0,
    "topic_urn": "string"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "Content-Type": "value",
    "X-Auth-Token": "value",
    "enterpriseProjectId": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WAF CreateAlertNoticeConfig --cli-profile=profileName --cli-jsonInput=request.json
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
    boolean    Whether to enable this feature.
    - **false**: disabled
    - **true**: enabled.
  topic_urn
    string    Theme.
  sendfreq
    integer    Interval, in minutes. When the notification type is attack event, this parameter specifies the interval at which an alarm notification is sent if the number of attacks reaches or exceeds the threshold. The value can be **5**, **15**, **30**, **60**, **120**, **360**, **720**, or **1440**. When the notification type is certificate expiration, this parameter specifies the interval at which an alarm notification is sent. The value can be **1440** (one day) or **10080** (one week), in minutes.
  locale
    string    Language.
  times
    integer    This parameter is mandatory when the notification type is set to protection event. WAF will report a notification when the number of attacks reaches the configured threshold.
  threat.[N]
    array<string>    Event type.
  prefer_html
    boolean    Reserved parameter, which can be ignored.
  notice_class
    string    Notification type.
  nearly_expired_time
    integer    Advance notification days.
  is_all_enterprise_project
    boolean    Whether all enterprise projects are included.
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
  "id": "85b8db31f300427cbba62ba8b33cf263",
  "is_all_enterprise_project": true,
  "locale": "zh-cn",
  "name": "test",
  "notice_class": "threat_alert_notice",
  "sendfreq": 30,
  "times": 1,
  "topic_urn": "urn:smn:cn-north-7:550500b49078408682d0d4f7d923f3e1:ces_lgs_test"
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

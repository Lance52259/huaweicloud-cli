# DeleteAlertNoticeConfig

This API is used to delete an alarm notification configuration.

- Service: WAF (WAF)
- API Version: v1
- Request: `DELETE /v2/{{project_id}}/waf/alert/{{alert_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    required    string    header    **Definition**
    zh-cn/en-us
    **Constraints**
    N/A
    **Range**
    - **zh-cn**
    - **en-us**
    
    **Default Value**
    N/A
  --alert_id
    required    string    path    **Definition**
    Alarm notification ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

```bash
hcloud WAF DeleteAlertNoticeConfig --cli-profile=profileName --project_id=value --X-Language=value --alert_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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

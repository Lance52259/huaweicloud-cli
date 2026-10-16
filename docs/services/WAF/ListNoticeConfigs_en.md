# ListNoticeConfigs

This API is used to query configuration of alarm notifications.

- Service: WAF (WAF)
- API Version: v1
- Request: `GET /v2/{{project_id}}/waf/alerts`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enterprise_project_id
    optional    string    query    **Definition**
    Obtain the enterprise project ID by calling the **ListEnterpriseProject** API of Enterprise Project Management Service (EPS). To obtain the resource details in all enterprise projects of a user, set this parameter to **all_granted_eps**.
    **Constraints**
    N/A
    **Range**
     - **0**: the default enterprise project.
     - **all_granted_eps**: all enterprise projects.
     - **A specific enterprise project ID**: Enter a maximum of 36 characters.
    
    **Default Value**
    0
```

## Examples

```bash
hcloud WAF ListNoticeConfigs --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number of configured alarm notifications.
  items.[N].id
    string    ID
  items.[N].name
    string    Alarm notification name.
  items.[N].enabled
    boolean    Whether to enable this feature.
    - **false**: disabled
    - **true**: enabled.
  items.[N].topic_urn
    string    Theme.
  items.[N].sendfreq
    integer    Interval, in minutes. When the notification type is attack event, this parameter specifies the interval at which an alarm notification is sent if the number of attacks reaches or exceeds the threshold. The value can be **5**, **15**, **30**, **60**, **120**, **360**, **720**, or **1440**. When the notification type is certificate expiration, this parameter specifies the interval at which an alarm notification is sent. The value can be **1440** (one day) or **10080** (one week), in minutes.
  items.[N].locale
    string    Language.
  items.[N].times
    integer    This parameter is mandatory when the notification type is set to protection event. WAF will report a notification when the number of attacks reaches the configured threshold.
  items.[N].threat.[N]
    array<string>    Event type.
  items.[N].prefer_html
    boolean    Reserved parameter, which can be ignored.
  items.[N].notice_class
    string    Notification type.
  items.[N].nearly_expired_time
    integer    Advance notification days.
  items.[N].is_all_enterprise_project
    boolean    Whether all enterprise projects are included.
  items.[N].enterprise_project_id
    string    Enterprise project ID.
  items.[N].update_time
    integer    Update time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
    {
      "enabled": true,
      "enterprise_project_id": "0",
      "id": "753231205d474fa78655760c8dbd9e6f",
      "is_all_enterprise_project": true,
      "locale": "zh-cn",
      "name": "test-demo33",
      "nearly_expired_time": 60,
      "notice_class": "cert_alert_notice",
      "prefer_html": false,
      "sendfreq": 10080,
      "threat": [],
      "times": 1,
      "topic_urn": "urn:smn:cn-north-7:550500b49078408682d0d4f7d923f3e1:ces_zyh_test",
      "update_time": 1664347553944
    }
  ],
  "total": 1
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

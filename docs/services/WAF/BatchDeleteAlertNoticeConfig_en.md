# BatchDeleteAlertNoticeConfig

This API is used to batch delete alarm notifications.

- Service: WAF (WAF)
- API Version: v1
- Request: `POST /v2/{{project_id}}/waf/alert/batch-delete`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    required    string    header    Language. The default value is **en-us**. **zh-cn**: Chinese; **en-us**: English.
  --enterpriseProjectId
    required    string    query    **Definition**
    Enterprise project ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --alert_notice_configs.[N].id
    optional    string    body    **Definition**
    Alarm ID, which uniquely identifies an alarm notification configuration. To query the ID, call the API for querying alarm notification configurations.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

```bash
hcloud WAF BatchDeleteAlertNoticeConfig --cli-profile=profileName --project_id=value --X-Language=value --enterpriseProjectId=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  alert_notice_configs.[N].id
    string    **Definition**
    Alarm ID, which uniquely identifies an alarm notification configuration.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  alert_notice_configs.[N].enabled
    boolean    **Definition**
    Whether to enable the alarm notification configuration.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  alert_notice_configs.[N].topic_urn
    string    **Definition**
    Notification template, which is associated with the SMN topic URN used to send alarm notifications.
    To query the available topics, you can call the **CloudLogService** API used for querying SMN topics and find the topics in the **topic_urn** field in the response body.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  alert_notice_configs.[N].sendfreq
    integer    **Definition**
    Notification frequency, which controls the interval at which alarm notifications are sent.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  alert_notice_configs.[N].local
    string    **Definition**
    Region, which specifies the language or region-related configuration of alarm notifications.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  alert_notice_configs.[N].times
    integer    **Definition**
    Notification frequency, which works with **sendfreq** to control the alarm sending frequency.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  alert_notice_configs.[N].name
    string    **Definition**
    Alarm name, which is used to identify the name of the alarm notification configuration.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  alert_notice_configs.[N].notice_class
    string    **Definition**
    Alarm type, which is used to distinguish alarms in different scenarios, such as protection rule triggering and resource exceptions.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  alert_notice_configs.[N].nearly_expired_time
    integer    **Definition**
    Number of days in advance for expiration notifications.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  alert_notice_configs.[N].is_all_enterprise_project
    boolean    **Definition**
    Whether the alarm configuration is applicable to all enterprise projects.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  alert_notice_configs.[N].description
    string    **Definition**
    Description of the alarm notification configuration.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  alert_notice_configs.[N].prefer_html
    boolean    Reserved parameter, which can be ignored.
  alert_notice_configs.[N].threat.[N]
    array<string>    Alarm event type.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "alert_notice_configs": [
    {
      "id": "alert_notice_configs_id"
    }
  ]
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

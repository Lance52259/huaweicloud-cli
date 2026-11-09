# ListNotificationSettings

This API is used to obtain the message notification configuration list.

- Service: IAMAccessAnalyzer (IAMAccessAnalyzer)
- API Version: v1
- Request: `GET /v5/notification-settings`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --limit
    optional    integer    query    Maximum number of results on a page
  --marker
    optional    string    query    Page marker
```

## Examples

```bash
hcloud IAMAccessAnalyzer ListNotificationSettings --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  notification_settings.[N].id
    string    Unique identifier of the message notification configuration.
  notification_settings.[N].urn
    string    Unique resource identifier of the message notification configuration.
  notification_settings.[N].analyzer_id
    string    Unique identifier of an analyzer
  notification_settings.[N].analyzer_name
    string    Name of an analyzer
  notification_settings.[N].analyzer_type
    string    Type of an access analyzer.
    - **account**: account-level external access analyzer
    - **organization**: organization-level external access analyzer
    - **account_unused_access**: account-level unused access analyzer
    - **organization_unused_access**: organization-level unused access analyzer
    - **account_privilege_escalation**: account-level privilege escalation access analyzer
    - **account_iam_best_practice**: account-level IAM best practice analyzer
  notification_settings.[N].mc_switch
    boolean    Whether to enable message notifications.
  notification_settings.[N].smn_topic_urns.[N]
    array<string>    URN list of SMN topics configured for message notifications.
  notification_settings.[N].created_at
    string    Time when the message notification configuration is created.
  notification_settings.[N].updated_at
    string    Time when the message notification configuration was last updated.
  page_info.current_count
    integer    Number of items on the current page
  page_info.next_marker
    string    If present, it indicates that the available output is more than the output contained in the current response. Use this value in the marker request parameter in a subsequent call to the operation to get the next part of the output. You should repeat this operation until the next_marker response returns null.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "notification_settings": [
    {
      "analyzer_id": "3de500b3f6c74b0a8ef170656f8a6376",
      "analyzer_name": "external_analyzer_1",
      "analyzer_type": "account",
      "created_at": "2023-09-07T08:04:41.698Z",
      "id": "{notification_setting_id}",
      "mc_switch": true,
      "smn_topic_urns": [
        "urn:smn:cn-north-7:******:test1"
      ],
      "updated_at": "2023-09-07T08:04:41.698Z",
      "urn": "AccessAnalyzer:{region_id}:{domain_id}:notificationSetting:{notification_setting_id}"
    },
    {
      "analyzer_id": "7d866d909fda4e32b1fc2aae45c34a97",
      "analyzer_name": "external_analyzer_2",
      "analyzer_type": "account",
      "created_at": "2023-09-07T08:04:41.698Z",
      "id": "{notification_setting_id}",
      "mc_switch": true,
      "smn_topic_urns": [
        "urn:smn:cn-north-7:******:test1"
      ],
      "updated_at": "2023-09-07T08:04:41.698Z",
      "urn": "AccessAnalyzer:{region_id}:{domain_id}:notificationSetting:{notification_setting_id}"
    }
  ],
  "page_info": {
    "current_count": 2,
    "next_marker": null
  }
}
```
### Error response example (HTTP 400)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

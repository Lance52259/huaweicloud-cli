# ListNotificationSettings

This API is used to obtain the message notification configuration list.

- Service: IAMAccessAnalyzer (IAMAccessAnalyzer)
- API Version: v1
- Request: `GET /v5/notification-settings`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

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

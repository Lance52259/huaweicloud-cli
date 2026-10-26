# ShowNotificationSetting

This API is used to obtain a message notification configuration.

- Service: IAMAccessAnalyzer (IAMAccessAnalyzer)
- API Version: v1
- Request: `GET /v5/notification-settings/{{notification_setting_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --notification_setting_id
    required    string    path    Unique identifier of the message notification configuration.
```

## Examples

```bash
hcloud IAMAccessAnalyzer ShowNotificationSetting --cli-profile=profileName --notification_setting_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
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
### Error response example (HTTP 404)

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

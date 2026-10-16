# CreateNotificationSetting

This API is used to create a message notification configuration.

- Service: IAMAccessAnalyzer (IAMAccessAnalyzer)
- API Version: v1
- Request: `POST /v5/notification-settings`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --analyzer_id
    required    string    body    Unique identifier of an analyzer
  --mc_switch
    required    boolean    body    Whether to enable message notifications.
  --smn_topic_urns.[N]
    required    array<string>    body    -
```

## Examples

1. Run `hcloud IAMAccessAnalyzer CreateNotificationSetting --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IAMAccessAnalyzer CreateNotificationSetting --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "analyzer_id": "value",
    "mc_switch": true,
    "smn_topic_urns": [
      {}
    ]
  }
}
```

```bash
hcloud IAMAccessAnalyzer CreateNotificationSetting --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "id": "1c8b66cc466943ad9f6238a19f6f6679"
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

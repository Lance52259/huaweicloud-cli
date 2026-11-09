# ShowBestPracticeDetails

This API is used to query the details of the latest successful governance maturity check.

- Service: RGC (RGC)
- API Version: v1
- Request: `GET /v1/best-practice/detection-details`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
```

## Examples

```bash
hcloud RGC ShowBestPracticeDetails --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  [N].check_item
    integer    Check item ID.
  [N].check_item_name
    string    Check item name.
  [N].risk_description
    string    Check item description.
  [N].result
    string    Check result.
  [N].scene
    string    Scenarios of eight domains.
  [N].risk_level
    string    Risk level.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "check_item": 1102,
  "check_item_name": "string",
  "result": "Compliant",
  "risk_description": "string",
  "risk_level": "high",
  "scene": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

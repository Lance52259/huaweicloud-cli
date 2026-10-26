# DisableMfaDeviceV5

This API is used to disable a specified virtual MFA device and disassociate it from the corresponding IAM user.

- Service: IAM (IAM)
- API Version: v5
- Request: `POST /v5/mfa-devices/disable`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --serial_number
    required    string    body    Serial number of a virtual MFA device.
  --user_id
    required    string    body    IAM user ID.
```

## Examples

```bash
hcloud IAM DisableMfaDeviceV5/v5 --cli-profile=profileName --serial_number=value --user_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Error response example (HTTP 400)

```json
{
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
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

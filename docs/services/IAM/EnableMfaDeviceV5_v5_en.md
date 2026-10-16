# EnableMfaDeviceV5

This API is used to enable a specified virtual MFA device and associate it with a specified IAM user.

- Service: IAM (IAM)
- API Version: v5
- Request: `POST /v5/mfa-devices/enable`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --authentication_code_first
    required    string    body    Verification code sent by a device.
  --authentication_code_second
    required    string    body    Subsequent verification code sent by a device.
  --serial_number
    required    string    body    Serial number of a virtual MFA device.
  --user_id
    required    string    body    IAM user ID.
```

## Examples

1. Run `hcloud IAM EnableMfaDeviceV5/v5 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IAM EnableMfaDeviceV5/v5 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "authentication_code_first": "value",
    "authentication_code_second": "value",
    "serial_number": "value",
    "user_id": "value"
  }
}
```

```bash
hcloud IAM EnableMfaDeviceV5/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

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

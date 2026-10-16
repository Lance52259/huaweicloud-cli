# CreateVirtualMfaDeviceV5

This API is used to create a virtual MFA device.

- Service: IAM (IAM)
- API Version: v5
- Request: `POST /v5/virtual-mfa-devices`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --user_id
    required    string    body    IAM user ID.
  --virtual_mfa_device_name
    required    string    body    Virtual MFA device name. The value contains 1 to 64 characters, including only letters, digits, underscores (_), and hyphens (-).
```

## Examples

```bash
hcloud IAM CreateVirtualMfaDeviceV5/v5 --cli-profile=profileName --user_id=value --virtual_mfa_device_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "virtual_mfa_device": {
    "base32_string_seed": "seed",
    "serial_number": "iam::accountid:mfa:name"
  }
}
```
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
### Error response example (HTTP 409)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

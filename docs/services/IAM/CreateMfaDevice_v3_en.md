# CreateMfaDevice

This API is used to create an MFA device.

 The API can be called using both the global endpoint and region-specific endpoints. For IAM endpoints, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?IAM).

- Service: IAM (IAM)
- API Version: v3
- Request: `POST /v3.0/OS-MFA/virtual-mfa-devices`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --virtual_mfa_device.name
    required    string    body    Device name. Minimum name length:1 Maximum name length:6
  --virtual_mfa_device.user_id
    required    string    body    ID of the IAM user for whom you will create the MFA device.
```

## Examples

```bash
hcloud IAM CreateMfaDevice/v3 --cli-profile=profileName --virtual_mfa_device.name=value --virtual_mfa_device.user_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 201) fields:

```text
  virtual_mfa_device.serial_number
    string    Serial number of the virtual MFA device.
  virtual_mfa_device.base32_string_seed
    string    Base32 seed, which a third-party system can use to generate a CAPTCHA code.
```

## Output Examples

### Successful response example (HTTP 201)

```json
"string"
```
### Error response example (HTTP 400)

```json
{
  "error_code": "IAM.0007",
  "error_msg": "Request parameter %(key)s is invalid."
}
```
### Error response example (HTTP 409)

```json
{
  "error_code": "IAM.0005",
  "error_msg": "Conflict occurred when attempting to store %(type)s - %(details)s."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

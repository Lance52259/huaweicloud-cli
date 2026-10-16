# DeleteBindingDevice

This API is used to unbind an MFA device.

 The API can be called using both the global endpoint and region-specific endpoints. For IAM endpoints, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?IAM).

- Service: IAM (IAM)
- API Version: v3
- Request: `PUT /v3.0/OS-MFA/mfa-devices/unbind`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --authentication_code
    required    string    body    Administrator: Enter a random 6-digit verification code.IAM user: Enter the MFA verification code.
  --serial_number
    required    string    body    Serial number of the virtual MFA device.
  --user_id
    required    string    body    ID of the user from whom you will unbind the MFA device.
```

## Examples

```bash
hcloud IAM DeleteBindingDevice/v3 --cli-profile=profileName --authentication_code=value --serial_number=value --user_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Error response example (HTTP 409)

```json
{
  "error_code": "IAM.0005",
  "error_msg": "Conflict occurred when attempting to store %(type)s - %(details)s."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

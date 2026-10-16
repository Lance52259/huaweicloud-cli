# UpdateLoginProtect

This API is provided for the [administrator](https://support.huaweicloud.com/en-us/usermanual-iam/iam_01_0001.html) to modify the operation protection setting.

 The API can be called using both the global endpoint and region-specific endpoints. For IAM endpoints, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?IAM).

- Service: IAM (IAM)
- API Version: v3
- Request: `PUT /v3.0/OS-USER/users/{{user_id}}/login-protect`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --user_id
    required    string    path    ID of the user whose login protection configuration is to be modified.
  --login_protect.enabled
    required    boolean    body    Indicates whether login protection has been enabled for an IAM user. The value can be true or false.
  --login_protect.verification_method
    required    string    body    Login authentication method of the IAM user. Options: sms, email, and vmfa.
```

## Examples

```bash
hcloud IAM UpdateLoginProtect/v3 --cli-profile=profileName --user_id=value --login_protect.enabled=true --login_protect.verification_method=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  login_protect.user_id
    string    IAM user ID.
  login_protect.enabled
    boolean    Indicates whether login protection has been enabled for the user. The value can be true or false.
  login_protect.verification_method
    string    Login authentication method of the IAM user. Options: sms, email, and vmfa.
```

## Output Examples

### Successful response example (HTTP 200)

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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

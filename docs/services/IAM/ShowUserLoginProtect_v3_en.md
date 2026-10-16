# ShowUserLoginProtect

This API can be used by the [administrator](https://support.huaweicloud.com/en-us/usermanual-iam/iam_01_0001.html) to query the login protection configuration of a specified IAM user or used by an IAM user to query their own login protection configuration.

 The API can be called using both the global endpoint and region-specific endpoints. For IAM endpoints, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?IAM).

- Service: IAM (IAM)
- API Version: v3
- Request: `GET /v3.0/OS-USER/users/{{user_id}}/login-protect`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --user_id
    required    string    path    IAM user ID. For details about how to obtain a user ID, see [Obtaining a User ID](https://support.huaweicloud.com/en-us/api-iam/iam_17_0002.html).
```

## Examples

```bash
hcloud IAM ShowUserLoginProtect/v3 --cli-profile=profileName --user_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  login_protect.enabled
    boolean    Indicates whether login protection has been enabled for an IAM user. The value can be true or false.
  login_protect.user_id
    string    IAM user ID.
  login_protect.verification_method
    string    Login authentication method of the IAM user.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "login_protect": {
    "enabled": true,
    "user_id": "16b26081f43d4c628c4bb88cf32e9f9b",
    "verification_method": "vmfa"
  }
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "IAM.0002",
  "error_msg": "You are not authorized to perform the requested action."
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "Iam.0004",
  "error_msg": "Could not find %(target)s: %(target_id)s."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "IAM.0006",
  "error_msg": "An unexpected error prevented the server from fulfilling your request."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

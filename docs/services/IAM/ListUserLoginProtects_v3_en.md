# ListUserLoginProtects

This API is provided for the [administrator](https://support.huaweicloud.com/en-us/usermanual-iam/iam_01_0001.html) to query the login protection configurations of IAM users.

 The API can be called using both the global endpoint and region-specific endpoints. For IAM endpoints, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?IAM).

- Service: IAM (IAM)
- API Version: v3
- Request: `GET /v3.0/OS-USER/login-protects`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
```

## Examples

```bash
hcloud IAM ListUserLoginProtects/v3 --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  login_protects.[N].enabled
    boolean    Indicates whether login protection has been enabled for an IAM user. The value can be true or false.
  login_protects.[N].user_id
    string    IAM user ID.
  login_protects.[N].verification_method
    string    Login authentication method of the IAM user.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "login_protects": [
    {
      "enabled": true,
      "user_id": "75226081f43d4c628c4bb88cf32e9f9b",
      "verification_method": "email"
    },
    {
      "enabled": true,
      "user_id": "16b26081f43d4c628c4bb88cf32e9f9b",
      "verification_method": "vmfa"
    },
    {
      "enabled": true,
      "user_id": "56b26081f43d4c628c4bb88cf32e9f9b",
      "verification_method": "sms"
    }
  ]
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
  "error_code": "IAM.0004",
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

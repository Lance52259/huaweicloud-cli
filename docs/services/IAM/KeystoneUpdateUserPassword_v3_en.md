# KeystoneUpdateUserPassword

This API can be used by an IAM user to change the login password.

 The API can be called using both the global endpoint and region-specific endpoints. For IAM endpoints, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?IAM).

- Service: IAM (IAM)
- API Version: v3
- Request: `POST /v3/users/{{user_id}}/password`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --user_id
    required    string    path    IAM user ID. For details about how to obtain a user ID, see [Obtaining a User ID](https://support.huaweicloud.com/en-us/api-iam/iam_17_0002.html).
  --user.original_password
    required    string    body    Old password of the IAM user.
  --user.password
    required    string    body    New password, which must meet the following requirements:
     - Can contain 6 to 32 characters. The default minimum password length is 6 characters.
    
     - Must contain at least two of the following character types: uppercase letters, lowercase letters, digits, and special characters.
    
     - Cannot contain the user's mobile number or email address.
    
     - Must meet the requirements of the [password policy](https://support.huaweicloud.com/en-us/usermanual-iam/iam_01_0607.html) configured on the account settings page.
    
     - Must be different from the old password.
```

## Examples

```bash
hcloud IAM KeystoneUpdateUserPassword/v3 --cli-profile=profileName --user_id=value --user.original_password=value --user.password=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

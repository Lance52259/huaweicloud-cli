# ShowPasswordPolicyV5

This API is used to query the account password policy.

- Service: IAM (IAM)
- API Version: v5
- Request: `GET /v5/password-policy`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
```

## Examples

```bash
hcloud IAM ShowPasswordPolicyV5/v5 --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  password_policy.maximum_consecutive_identical_chars
    integer    Maximum number of consecutive identical characters.
  password_policy.maximum_password_length
    integer    Maximum number of characters that a password can contain.
  password_policy.minimum_password_age
    integer    Minimum password age (minute).
  password_policy.minimum_password_length
    integer    Minimum number of characters that a password must contain.
  password_policy.password_reuse_prevention
    integer    Number of recent passwords disallowed.
  password_policy.password_not_username_or_invert
    boolean    Whether to disallow the username or the username spelled backwards for passwords. The default value is **true**, indicating that the password cannot be the username or the username spelled backwards.
  password_policy.password_requirements
    string    Characters that a password must contain.
  password_policy.password_validity_period
    integer    Password validity period (days).
  password_policy.password_char_combination
    integer    Minimum number of character types that a password must contain.
  password_policy.allow_user_to_change_password
    boolean    Indicates whether IAM users are allowed to change their passwords. This is not applicable to the root user.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "password_policy": {
    "allow_user_to_change_password": true,
    "maximum_consecutive_identical_chars": 0,
    "maximum_password_length": 32,
    "minimum_password_age": 0,
    "minimum_password_length": 8,
    "password_char_combination": 2,
    "password_not_username_or_invert": true,
    "password_requirements": "A password must contain at least two of the following: uppercase letters, lowercase letters, digits, and special characters.",
    "password_reuse_prevention": 1,
    "password_validity_period": 180
  }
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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# ShowDomainPasswordPolicy

This API is used to query the password policy.

 The API can be called using both the global endpoint and region-specific endpoints. For IAM endpoints, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?IAM).

- Service: IAM (IAM)
- API Version: v3
- Request: `GET /v3.0/OS-SECURITYPOLICY/domains/{{domain_id}}/password-policy`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    required    string    path    Account ID. For details about how to obtain the account ID, see [Obtaining Account, IAM User, Group, Project, and Agency Information](https://support.huaweicloud.com/en-us/api-iam/iam_17_0002.html).
```

## Examples

```bash
hcloud IAM ShowDomainPasswordPolicy/v3 --cli-profile=profileName --domain_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  password_policy.maximum_consecutive_identical_chars
    integer    Maximum number of times that a character is allowed to consecutively present in a password.
  password_policy.maximum_password_length
    integer    Maximum number of characters that a password can contain.
  password_policy.minimum_password_age
    integer    Minimum period (minutes) after which users are allowed to make a password change.
  password_policy.minimum_password_length
    integer    Minimum number of characters that a password must contain.
  password_policy.number_of_recent_passwords_disallowed
    integer    Number of previously used passwords that are not allowed.
  password_policy.password_not_username_or_invert
    boolean    Indicates whether the password can be the username or the username spelled backwards.
  password_policy.password_requirements
    string    Characters that a password must contain.
  password_policy.password_validity_period
    integer    Password validity period (days).
  password_policy.password_char_combination
    integer    Minimum number of character types that a password must contain. Value range: 2–4.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "password_policy": {
    "maximum_consecutive_identical_chars": 3,
    "maximum_password_length": 32,
    "minimum_password_age": 20,
    "minimum_password_length": 6,
    "number_of_recent_passwords_disallowed": 2,
    "password_char_combination": 2,
    "password_not_username_or_invert": false,
    "password_requirements": "A password must contain at least two of the following: uppercase letters, lowercase letters, digits, and special characters.",
    "password_validity_period": 60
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

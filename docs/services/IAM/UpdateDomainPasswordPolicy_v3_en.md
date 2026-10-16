# UpdateDomainPasswordPolicy

This API is provided for the [administrator](https://support.huaweicloud.com/en-us/usermanual-iam/iam_01_0001.html) to modify the password policy.

 The API can be called using both the global endpoint and region-specific endpoints. For IAM endpoints, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?IAM).

- Service: IAM (IAM)
- API Version: v3
- Request: `PUT /v3.0/OS-SECURITYPOLICY/domains/{{domain_id}}/password-policy`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    required    string    path    Account ID. For details about how to obtain the account ID, see [Obtaining the Account ID](https://support.huaweicloud.com/en-us/api-iam/iam_17_0002.html).
  --password_policy.maximum_consecutive_identical_chars
    optional    integer    body    Maximum number of times that a character is allowed to consecutively present in a password. Value range: 0–32.
  --password_policy.minimum_password_age
    optional    integer    body    Minimum period (minutes) after which users are allowed to make a password change. Value range: 0–1440.
  --password_policy.minimum_password_length
    optional    integer    body    Minimum number of characters that a password must contain. Value range: 6–32.
  --password_policy.number_of_recent_passwords_disallowed
    optional    integer    body    Number of previously used passwords that are not allowed. Value range: 0–10.
  --password_policy.password_char_combination
    optional    integer    body    Minimum number of character types that a password must contain. Value range: 2–4.
  --password_policy.password_not_username_or_invert
    optional    boolean    body    Indicates whether the password can be the username or the username spelled backwards.
  --password_policy.password_validity_period
    optional    integer    body    Password validity period (days). Value range: 0–180. Value 0 indicates that this requirement does not apply.
```

## Examples

1. Run `hcloud IAM UpdateDomainPasswordPolicy/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IAM UpdateDomainPasswordPolicy/v3 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "password_policy": {
      "maximum_consecutive_identical_chars": 1,
      "minimum_password_age": 1,
      "minimum_password_length": 1,
      "number_of_recent_passwords_disallowed": 1,
      "password_char_combination": 1,
      "password_not_username_or_invert": true,
      "password_validity_period": 1
    }
  },
  "path": {
    "domain_id": "value"
  }
}
```

```bash
hcloud IAM UpdateDomainPasswordPolicy/v3 --cli-profile=profileName --cli-jsonInput=request.json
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
    "minimum_password_length": 8,
    "number_of_recent_passwords_disallowed": 2,
    "password_char_combination": 2,
    "password_not_username_or_invert": true,
    "password_requirements": "A password must contain at least two of the following: uppercase letters, lowercase letters, digits, and special characters.",
    "password_validity_period": 60
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "IAM.0072",
  "error_msg": "'%(key)s' is a required property."
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "IAM.0002",
  "error_msg": "You are not authorized to perform the requested action."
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

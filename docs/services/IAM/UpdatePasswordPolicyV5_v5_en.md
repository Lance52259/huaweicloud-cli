# UpdatePasswordPolicyV5

This API is used to modify the account password policy.

- Service: IAM (IAM)
- API Version: v5
- Request: `PUT /v5/password-policy`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --allow_user_to_change_password
    optional    boolean    body    Indicates whether IAM users are allowed to change their passwords. This is not applicable to the root user.
  --maximum_consecutive_identical_chars
    optional    integer    body    The maximum number of times that a character is allowed to consecutively present in a password. Value range: [0,32].
  --minimum_password_age
    optional    integer    body    The minimum period (minutes) after which users are allowed to make a password change. Value range: [0,1440].
  --minimum_password_length
    optional    integer    body    The minimum number of characters that a password must contain. Value range: [8,32].
  --password_char_combination
    optional    integer    body    The minimum number of character types that a password must contain. Value range: [2,4].
  --password_not_username_or_invert
    optional    boolean    body    Whether to disallow the username or the username spelled backwards for passwords. The default value is **true**, indicating that the password cannot be the username or the username spelled backwards.
  --password_reuse_prevention
    optional    integer    body    The number of times that a password cannot be reused. Value range: [0,24].
  --password_validity_period
    optional    integer    body    Password validity period (days). Value range: [0,180].
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IAM UpdatePasswordPolicyV5/v5 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IAM UpdatePasswordPolicyV5/v5 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "allow_user_to_change_password": true,
    "maximum_consecutive_identical_chars": 0,
    "minimum_password_age": 0,
    "minimum_password_length": 0,
    "password_char_combination": 0,
    "password_not_username_or_invert": true,
    "password_reuse_prevention": 0,
    "password_validity_period": 0
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IAM UpdatePasswordPolicyV5/v5 --cli-profile=profileName --cli-jsonInput=request.json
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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

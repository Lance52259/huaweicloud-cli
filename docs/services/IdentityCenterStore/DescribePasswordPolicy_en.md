# DescribePasswordPolicy

This API is used to query custom password policies. This API can be called only from the organization's management account or from a delegated administrator account of a cloud service.

- Service: IdentityCenterStore (IdentityCenterStore)
- API Version: v1
- Request: `GET /v1/identity-stores/{{identity_store_id}}/password-policy`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Security-Token
    optional    string    header    Security token (session token) of your temporary security credentials. If a temporary security credential is used, this header is required.
  --identity_store_id
    required    string    path    Globally unique ID of an identity source.
```

## Examples

```bash
hcloud IdentityCenterStore DescribePasswordPolicy --cli-profile=profileName --identity_store_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  password_policy
    string    Custom password policy information.
  password_policy.minimum_password_length
    integer    Minimum password length.
  password_policy.require_lowercase_characters
    boolean    Whether lowercase letters are required.
  password_policy.require_numbers
    boolean    Whether digits are required.
  password_policy.require_symbols
    boolean    Whether special characters are required.
  password_policy.require_uppercase_characters
    boolean    Whether uppercase letters are required.
  password_policy.max_password_age
    integer    Password validity period.
  password_policy.password_reuse_prevention
    integer    Password reuse limit. The default value is 1.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "password_policy": {
    "minimum_password_length": 8,
    "password_reuse_prevention": 1,
    "require_lowercase_characters": true,
    "require_numbers": true,
    "require_symbols": true,
    "require_uppercase_characters": true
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

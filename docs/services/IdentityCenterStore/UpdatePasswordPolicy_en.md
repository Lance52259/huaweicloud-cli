# UpdatePasswordPolicy

This API is used to update custom password policies. This API can be called only from the organization's management account or from a delegated administrator account of a cloud service.

- Service: IdentityCenterStore (IdentityCenterStore)
- API Version: v1
- Request: `PUT /v1/identity-stores/{{identity_store_id}}/password-policy`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Security-Token
    optional    string    header    Security token (session token) of your temporary security credentials. If a temporary security credential is used, this header is required.
  --identity_store_id
    required    string    path    Globally unique ID of an identity source.
  --password_policy.max_password_age
    optional    integer    body    Password validity period.
  --password_policy.minimum_password_length
    optional    integer    body    Minimum password length.
  --password_policy.password_reuse_prevention
    optional    integer    body    Password reuse limit. The default value is 1.
  --password_policy.require_lowercase_characters
    optional    boolean    body    Whether lowercase letters are required.
  --password_policy.require_numbers
    optional    boolean    body    Whether digits are required.
  --password_policy.require_symbols
    optional    boolean    body    Whether special characters are required.
  --password_policy.require_uppercase_characters
    optional    boolean    body    Whether uppercase letters are required.
```

## Examples

1. Run `hcloud IdentityCenterStore UpdatePasswordPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IdentityCenterStore UpdatePasswordPolicy --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "password_policy": {
      "max_password_age": 1,
      "minimum_password_length": 1,
      "password_reuse_prevention": 1,
      "require_lowercase_characters": true,
      "require_numbers": true,
      "require_symbols": true,
      "require_uppercase_characters": true
    }
  },
  "path": {
    "identity_store_id": "value"
  }
}
```

```bash
hcloud IdentityCenterStore UpdatePasswordPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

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

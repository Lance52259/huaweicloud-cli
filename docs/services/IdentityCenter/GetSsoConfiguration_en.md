# GetSsoConfiguration

This API is used to query configurations of an IAM Identity Center instance, including identity authentication and session management configurations. This API can be called only from the organization's management account or from a delegated administrator account of a cloud service.

- Service: IdentityCenter (IdentityCenter)
- API Version: v1
- Request: `GET /v1/instances/{{instance_id}}/sso-configuration`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Security-Token
    optional    string    header    Security token (session token) of your temporary security credentials. If a temporary security credential is used, this header is required.
  --instance_id
    required    string    path    Globally unique ID of an IAM Identity Center instance.
```

## Examples

```bash
hcloud IdentityCenter GetSsoConfiguration --cli-profile=profileName --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  sso_configuration
    string    IAM Identity Center instance configuration.
  sso_configuration.mfa_mode
    string    Effective mode of MFA.
  sso_configuration.no_mfa_signin_behavior
    string    Available login behavior when an MFA device is not registered.
  sso_configuration.no_password_signin_behavior
    string    Login without a password.
  sso_configuration.allowed_mfa_types.[N]
    array<string>    Allowed MFA types.
  sso_configuration.session_configuration
    string    Session validity configuration.
  sso_configuration.session_configuration.max_authentication_age
    string    Effective time of a session.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "sso_configuration": {
    "allowed_mfa_types": [
      "TOTP"
    ],
    "mfa_mode": "ALWAYS_ON",
    "no_mfa_signin_behavior": "ALLOWED",
    "no_password_signin_behavior": "BLOCKED",
    "session_configuration": {
      "max_authentication_age": "PT8H"
    }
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
### Error response example (HTTP 404)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# UpdateSsoConfiguration

This API is used to configure an IAM Identity Center instance, including identity authentication configuration and session management. This API can be called only from the organization's management account or from a delegated administrator account of a cloud service.

- Service: IdentityCenter (IdentityCenter)
- API Version: v1
- Request: `POST /v1/instances/{{instance_id}}/sso-configuration`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Security-Token
    optional    string    header    Security token (session token) of your temporary security credentials. If a temporary security credential is used, this header is required.
  --instance_id
    required    string    path    Globally unique ID of an IAM Identity Center instance.
  --configuration_type
    required    string    body    Configuration type.
  --sso_configuration.allowed_mfa_types.[N]
    optional    array<string>    body    Allowed MFA types.
  --sso_configuration.mfa_mode
    optional    string    body    Effective mode of MFA.
  --sso_configuration.no_mfa_signin_behavior
    optional    string    body    Available login behavior when an MFA device is not registered.
  --sso_configuration.no_password_signin_behavior
    optional    string    body    Login without a password.
  --sso_configuration.session_configuration.max_authentication_age
    optional    string    body    Effective time of a session.
```

## Examples

1. Run `hcloud IdentityCenter UpdateSsoConfiguration --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IdentityCenter UpdateSsoConfiguration --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "configuration_type": "value",
    "sso_configuration": {
      "allowed_mfa_types": [
        {}
      ],
      "mfa_mode": "value",
      "no_mfa_signin_behavior": "value",
      "no_password_signin_behavior": "value",
      "session_configuration": {
        "max_authentication_age": "value"
      }
    }
  },
  "path": {
    "instance_id": "value"
  }
}
```

```bash
hcloud IdentityCenter UpdateSsoConfiguration --cli-profile=profileName --cli-jsonInput=request.json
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

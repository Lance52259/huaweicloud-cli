# UpdateSsoConfiguration

This API is used to configure an IAM Identity Center instance, including identity authentication configuration and session management. This API can be called only from the organization's management account or from a delegated administrator account of a cloud service.

- Service: IdentityCenter (IdentityCenter)
- API Version: v1
- Request: `POST /v1/instances/{{instance_id}}/sso-configuration`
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
  --configuration_type
    required    string    body    Configuration type.
  --sso_configuration
    required    string    body    Information about instance configurations.
  --sso_configuration.allowed_mfa_types.[N]
    optional    array<string>    body    Allowed MFA types.
  --sso_configuration.mfa_mode
    optional    string    body    Effective mode of MFA.
  --sso_configuration.no_mfa_signin_behavior
    optional    string    body    Available login behavior when an MFA device is not registered.
  --sso_configuration.no_password_signin_behavior
    optional    string    body    Login without a password.
  --sso_configuration.session_configuration
    optional    string    body    Session validity configuration.
  --sso_configuration.session_configuration.max_authentication_age
    optional    string    body    Effective time of a session.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IdentityCenter UpdateSsoConfiguration --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IdentityCenter UpdateSsoConfiguration --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "configuration_type": "APP_AUTHENTICATION_CONFIGURATION",
    "sso_configuration": {
      "allowed_mfa_types": [
        {}
      ],
      "mfa_mode": "CONTEXT_AWARE",
      "no_mfa_signin_behavior": "ALLOWED_WITH_ENROLLMENT",
      "no_password_signin_behavior": "BLOCKED",
      "session_configuration": {
        "max_authentication_age": "string"
      }
    }
  },
  "path": {
    "instance_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IdentityCenter UpdateSsoConfiguration --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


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

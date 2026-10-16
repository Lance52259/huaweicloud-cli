# UpdateOpenIdConnectConfig

Modifying an OpenID Connect Identity Provider

- Service: IAM (IAM)
- API Version: v3
- Request: `PUT /v3.0/OS-FEDERATION/identity-providers/{{idp_id}}/openid-connect-config`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --idp_id
    required    string    path    Identity provider ID.
  --openid_connect_config.access_mode
    optional    string    body    Access type:
     program_console: programmatic access and management console access.
     program: programmatic access only.
  --openid_connect_config.authorization_endpoint
    optional    string    body    Authorization endpoint of the OpenID Connect identity provider. This field is required only if the access type is set to programmatic access and management console access.
  --openid_connect_config.client_id
    optional    string    body    ID of a client registered with the OpenID Connect identity provider.
  --openid_connect_config.idp_url
    optional    string    body    URL of the OpenID Connect identity provider. This field corresponds to the iss field in the ID token.
  --openid_connect_config.response_mode
    optional    string    body    Response mode. The options include form_post and fragment. This field is required only if the access type is set to programmatic access and management console access.
  --openid_connect_config.response_type
    optional    string    body    Response type. The value is id_token. This field is required only if the access type is set to programmatic access and management console access.
  --openid_connect_config.scope
    optional    string    body    Scopes of authorization requests. This field is required only if the access type is set to programmatic access and management console access. The options include openid, email, and profile. Custom scopes can be defined using letters and digits. One to ten options can be used and separated with spaces. The option openid must be included. The length limit is 255 characters. For example, "openid", "openid email", "openid profile", and "openid email profile".
  --openid_connect_config.signing_key
    optional    string    body    Public key used to sign the ID token of the OpenID Connect identity provider.
```

## Examples

1. Run `hcloud IAM UpdateOpenIdConnectConfig/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IAM UpdateOpenIdConnectConfig/v3 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "openid_connect_config": {
      "access_mode": "value",
      "authorization_endpoint": "value",
      "client_id": "value",
      "idp_url": "value",
      "response_mode": "value",
      "response_type": "value",
      "scope": "value",
      "signing_key": "value"
    }
  },
  "path": {
    "idp_id": "value"
  }
}
```

```bash
hcloud IAM UpdateOpenIdConnectConfig/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  openid_connect_config.access_mode
    string    Access type:
     program_console: programmatic access and management console access.
     program: programmatic access only.
  openid_connect_config.idp_url
    string    URL of the OpenID Connect identity provider. This field corresponds to the iss field in the ID token.
  openid_connect_config.client_id
    string    ID of a client registered with the OpenID Connect identity provider.
  openid_connect_config.authorization_endpoint
    string    Authorization endpoint of the OpenID Connect identity provider. This field is required only if the access type is set to programmatic access and management console access.
  openid_connect_config.scope
    string    Scopes of authorization requests. This field is required only if the access type is set to programmatic access and management console access. The options include openid, email, and profile. Custom scopes can be defined using letters and digits. One to ten options can be used and separated with spaces. The option openid must be included. The length limit is 255 characters. For example, "openid", "openid email", "openid profile", and "openid email profile".
  openid_connect_config.response_type
    string    Response type. Currently, id_token is supported. This field is required only if the access type is set to programmatic access and management console access.
  openid_connect_config.response_mode
    string    Response mode. The options include form_post and fragment. This field is required only if the access type is set to programmatic access and management console access.
  openid_connect_config.signing_key
    string    Public key used to sign the ID token of the OpenID Connect identity provider.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "openid_connect_config": {
    "access_mode": "program_console",
    "authorization_endpoint": "https://accounts.example.com/o/oauth2/v2/auth",
    "client_id": "client_id_example",
    "idp_url": "https://accounts.example.com",
    "response_mode": "form_post",
    "response_type": "id_token",
    "scope": "openid",
    "signing_key": "{\"keys\":[{\"kty\":\"RSA\",\"e\":\"AQAB\",\"use\":\"sig\",\"n\":\"example\",\"kid\":\"kid_example\",\"alg\":\"RS256\"}]}"
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "IAM.0011",
  "error_msg": "Request body is invalid."
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "IAM.0001",
  "error_msg": "The request you have made requires authentication."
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

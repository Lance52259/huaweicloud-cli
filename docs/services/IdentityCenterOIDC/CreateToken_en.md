# CreateToken

This API is used to create an access token.

- Service: IdentityCenterOIDC (IdentityCenterOIDC)
- API Version: v1
- Request: `POST /v1/tokens`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --client_id
    required    string    body    Unique ID of the client
  --client_secret
    required    string    body    Secret string generated for the client to obtain authorization from services in subsequent calls
  --grant_type
    required    string    body    Authorization type, which can be authorization code, device code, client credential, and refresh token
  --code
    optional    string    body    Authorization code received from the authorization service. This parameter is required when executing an authorization request to obtain access to the token.
  --device_code
    optional    string    body    Used only when the authorization type (grant_type) is the device code (urn:ietf:params:oauth:grant-type:device_code).
  --redirect_uri
    optional    string    body    Application URL that will receive the authorization code. The user authorizes a service to send a request to this URL.
  --refresh_token
    optional    string    body    Refresh token, which can be used to obtain a new access token after the original access token expires
  --scopes.[N]
    optional    array<string>    body    List of scopes defined by a client to restrict permissions for access token authorization
```

## Examples

1. Run `hcloud IdentityCenterOIDC CreateToken --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IdentityCenterOIDC CreateToken --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "client_id": "value",
    "client_secret": "value",
    "code": "value",
    "device_code": "value",
    "grant_type": "value",
    "redirect_uri": "value",
    "refresh_token": "value",
    "scopes": [
      {}
    ]
  }
}
```

```bash
hcloud IdentityCenterOIDC CreateToken --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "token_info": {
    "access_token": "example_access_token",
    "expires_in": 1684955360,
    "id_token": "example_access_token",
    "refresh_token": null,
    "token_type": "Bearer"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

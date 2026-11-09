# CreateToken

This API is used to create an access token.

- Service: IdentityCenterOIDC (IdentityCenterOIDC)
- API Version: v1
- Request: `POST /v1/tokens`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IdentityCenterOIDC CreateToken --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IdentityCenterOIDC CreateToken --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "client_id": "string",
    "client_secret": "string",
    "code": "string",
    "device_code": "string",
    "grant_type": "authorization_code",
    "redirect_uri": "string",
    "refresh_token": "string",
    "scopes": [
      {}
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IdentityCenterOIDC CreateToken --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  token_info.access_token
    string    Opaque token used to access IAM Identity Center resources assigned to users
  token_info.expires_in
    integer    Expiration time (in seconds) of an access token
  token_info.id_token
    string    Opaque token used to identify a user
  token_info.refresh_token
    string    Refresh token, which can be used to obtain a new access token after the original access token expires
  token_info.token_type
    string    Used to notify the client that the returned token is an access token. The value is BearerToken currently.
```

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

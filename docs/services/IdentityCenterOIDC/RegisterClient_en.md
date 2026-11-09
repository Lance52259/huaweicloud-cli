# RegisterClient

This API is used to register a client in IAM Identity Center, which allows the client to initiate device authorization. The output should be persistent for reuse by authentication requests.

- Service: IdentityCenterOIDC (IdentityCenterOIDC)
- API Version: v1
- Request: `POST /v1/clients`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --client_name
    required    string    body    Client name
  --client_type
    required    string    body    Client type. Only the public client is supported.
  --grant_types.[N]
    required    array<string>    body    OAuth2.0 authorization type that a client can use at the token endpoint
  --response_types.[N]
    required    array<string>    body    OAuth2.0 authorization type that a client can use at the authorization endpoint
  --token_endpoint_auth_method
    required    string    body    Authentication method required to send a request to the token endpoint
  --scopes.[N]
    optional    array<string>    body    List of scopes defined by a client to restrict permissions for access token authorization
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IdentityCenterOIDC RegisterClient --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IdentityCenterOIDC RegisterClient --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "client_name": "string",
    "client_type": "public",
    "grant_types": [
      {}
    ],
    "response_types": [
      {}
    ],
    "scopes": [
      {}
    ],
    "token_endpoint_auth_method": "client_secret_post"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IdentityCenterOIDC RegisterClient --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  client_info.authorization_endpoint
    string    Authorization endpoint requested from a client
  client_info.client_id
    string    Unique ID of a client application
  client_info.client_id_issued_at
    integer    Registration time of the client ID and secret key
  client_info.client_secret
    string    Secret string generated for the client to obtain authorization from services in subsequent calls
  client_info.client_secret_expires_at
    integer    Expiration time of the client ID and secret key
  client_info.token_endpoint
    string    Endpoint from which a client can obtain an access token
  client_info.scopes.[N]
    array<string>    List of registered scopes for subsequent authorization of access tokens for a client
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "client_info": {
    "authorization_endpoint": "https://example-region-oidc.examplehh.com:443/v1/authorize",
    "client_id": "example_client_id",
    "client_id_issued_at": 1677175760,
    "client_secret": "example_client_secret",
    "client_secret_expires_at": 1684951760,
    "scopes": [
      "openid"
    ],
    "token_endpoint": "https://example-region-oidc.examplehh.com:443/v1/tokens"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# RegisterClient

This API is used to register a client in IAM Identity Center, which allows the client to initiate device authorization. The output should be persistent for reuse by authentication requests.

- Service: IdentityCenterOIDC (IdentityCenterOIDC)
- API Version: v1
- Request: `POST /v1/clients`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud IdentityCenterOIDC RegisterClient --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IdentityCenterOIDC RegisterClient --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "client_name": "value",
    "client_type": "value",
    "grant_types": [
      {}
    ],
    "response_types": [
      {}
    ],
    "scopes": [
      {}
    ],
    "token_endpoint_auth_method": "value"
  }
}
```

```bash
hcloud IdentityCenterOIDC RegisterClient --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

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

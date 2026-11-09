# CreateBearerToken

This API is used to create an access token. This API can be called only from the organization's management account or from a delegated administrator account of a cloud service.

- Service: IdentityCenterStore (IdentityCenterStore)
- API Version: v1
- Request: `POST /v1/identity-stores/{{identity_store_id}}/tenant/{{tenant_id}}/bearer-token`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Security-Token
    optional    string    header    Security token (session token) of your temporary security credentials. If a temporary security credential is used, this header is required.
  --identity_store_id
    required    string    path    Globally unique ID of an identity source.
  --tenant_id
    required    string    path    Globally unique ID of an automatically preset configuration.
```

## Examples

```bash
hcloud IdentityCenterStore CreateBearerToken --cli-profile=profileName --identity_store_id=value --tenant_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  creation_time
    number    Creation time.
  expiration_time
    number    Expiration time.
  token
    string    Access token.
  token_id
    string    Globally unique ID of an access token.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "creation_time": 1754278569275,
  "expiration_time": 1785814569000,
  "token": "eyJraWQiOiJmZUV4U0oxRV***************83yzVQVY",
  "token_id": "715ad873-3b32-48a3-a08f-50xxxxx"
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

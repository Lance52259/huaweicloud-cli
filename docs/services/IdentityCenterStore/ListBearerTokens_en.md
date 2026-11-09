# ListBearerTokens

This API is used to list access tokens. This API can be called only from the organization's management account or from a delegated administrator account of a cloud service.

- Service: IdentityCenterStore (IdentityCenterStore)
- API Version: v1
- Request: `GET /v1/identity-stores/{{identity_store_id}}/tenant/{{tenant_id}}/bearer-token`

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
hcloud IdentityCenterStore ListBearerTokens --cli-profile=profileName --identity_store_id=value --tenant_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  bearer_tokens.[N].creation_time
    number    Creation time.
  bearer_tokens.[N].expiration_time
    number    Expiration time.
  bearer_tokens.[N].token_id
    string    Globally unique ID of an access token.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "bearer_tokens": [
    {
      "creation_time": 1754277891140,
      "expiration_time": 1785813891000,
      "token_id": "5bd76fe3-48cc-4e4b-a235-a4e6xxxx"
    },
    {
      "creation_time": 1754278569276,
      "expiration_time": 1785814569000,
      "token_id": "715ad873-3b32-48a3-a08f-50fxxxxxx7"
    }
  ]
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

# RemoveClientIDFromOIDCProviderV5

This API is used to remove a specified client ID from the client ID list of an IAM OIDC provider.

- Service: IAM (IAM)
- API Version: v5
- Request: `POST /v5/oidc-providers/{{provider_id}}/remove-client-id`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --provider_id
    required    string    path    Provider ID. The value must contain 1 to 64 characters. Only letters, digits, and hyphens (-) are allowed.
  --client_id
    required    string    body    **Definition**
    Client ID to be removed from the OIDC provider.
    
    **Constraints**
    Length range: 1 to 255.
    
    **Range**
    N/A
    
    **Default Value**
    N/A
```

## Examples

```bash
hcloud IAM RemoveClientIDFromOIDCProviderV5/v5 --cli-profile=profileName --provider_id=value --client_id=value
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
### Error response example (HTTP 404)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```
### Error response example (HTTP 409)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# UpdateOIDCProviderV5

This API is used to modify the description of an OpenID Connect (OIDC) IdP in IAM.

- Service: IAM (IAM)
- API Version: v5
- Request: `PUT /v5/oidc-providers/{{provider_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --provider_id
    required    string    path    Provider ID. The value must contain 1 to 64 characters. Only letters, digits, and hyphens (-) are allowed.
  --description
    optional    string    body    **Definition**
    Description of an identity provider.
    
    **Constraints**
    The value contains 0 to 255 characters.
    
    **Range**
    The value cannot contain the following special characters: @#%&<>\$^*.
    
    **Default Value**
    N/A
```

## Examples

```bash
hcloud IAM UpdateOIDCProviderV5/v5 --cli-profile=profileName --provider_id=value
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

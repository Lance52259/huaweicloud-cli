# ShowOIDCProviderV5

This API is used to query details about an OpenID Connect (OIDC) IdP.

- Service: IAM (IAM)
- API Version: v5
- Request: `GET /v5/oidc-providers/{{provider_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --provider_id
    required    string    path    Provider ID. The value must contain 1 to 64 characters. Only letters, digits, and hyphens (-) are allowed.
```

## Examples

```bash
hcloud IAM ShowOIDCProviderV5/v5 --cli-profile=profileName --provider_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  oidc_provider
    object    **Definition**
    OIDC provider.
    
    **Range**
    N/A
  oidc_provider.client_ids
    array    **Definition**
    List of client IDs.
    
    **Range**
    The array contains 1 to 100 elements. Each element contains 1 to 255 characters.
  oidc_provider.created_at
    string    **Definition**
    Time when a provider was created.
    
    **Range**
    N/A
  oidc_provider.description
    string    **Definition**
    Description of an identity provider.
    
    **Range**
    The value can contain a maximum of 255 characters and cannot contain the following special characters: @#%&<>\$^*.
  oidc_provider.name
    string    **Definition**
    Name of an OIDC identity provider.
    
    **Range**
    The value must contain 1 to 64 characters, including only letters, digits, underscores (_), and hyphens (-).
  oidc_provider.provider_id
    string    **Definition**
    ID of an OIDC identity provider.
    
    **Range**
    The value must contain 1 to 64 characters, including only letters, digits, and hyphens (-).
  oidc_provider.tags
    array    **Definition**
    List of custom tags.
    
    **Range**
    The array length is not involved.
  oidc_provider.tags.tag_key
    string    **Definition**
    Tag key.
    
    **Range**
    The value can contain 1 to 64 characters, including letters, digits, spaces, and the following special characters: _.:=+-@. The value cannot start or end with a space or start with **_sys_**.
  oidc_provider.tags.tag_value
    string    **Definition**
    Tag value.
    
    **Range**
    The value can contain 0 to 128 characters, including letters, digits, spaces, and the following special characters: _.:/=+-@. It can also be an empty string.
  oidc_provider.thumbprints
    array    **Definition**
    List of server certificate fingerprints of an OIDC identity provider.
    
    **Range**
    The array contains 1 to 5 elements. Each element contains 64 characters, including letters and digits.
  oidc_provider.url
    string    **Definition**
    URL of an OIDC identity provider.
    
    **Range**
    The value can contain 1 to 255 characters.
  oidc_provider.urn
    string    **Definition**
    Uniform resource name.
    
    **Range**
    The value can contain 16 to 1,500 characters, including only letters, digits, and the following special characters: /=_:-.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "oidc_provider": {
    "client_ids": [
      "string"
    ],
    "created_at": "string",
    "description": "string",
    "name": "string",
    "provider_id": "string",
    "tags": [
      {
        "tag_key": "string",
        "tag_value": "string"
      }
    ],
    "thumbprints": [
      "string"
    ],
    "url": "string",
    "urn": "string"
  }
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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

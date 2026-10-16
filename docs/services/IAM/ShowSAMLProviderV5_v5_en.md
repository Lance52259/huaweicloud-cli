# ShowSAMLProviderV5

This API is used to query details about SAML 2.0 IdPs.

- Service: IAM (IAM)
- API Version: v5
- Request: `GET /v5/saml-providers/{{provider_id}}`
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
hcloud IAM ShowSAMLProviderV5/v5 --cli-profile=profileName --provider_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  saml_provider
    object    **Definition**
    SAML provider.
    
    **Range**
    N/A
  saml_provider.assertion_encryption_mode
    string    **Definition**
    Encryption settings of the SAML identity provider.
    
    **Range**
    The value can be "Required" or "Allowed".
  saml_provider.created_at
    string    **Definition**
    Time when the SAML identity provider was created.
    
    **Range**
    N/A
  saml_provider.description
    string    **Definition**
    Description of an identity provider.
    
    **Range**
    The value can contain 0 to 255 characters and cannot contain the following special characters: @#%&<>\$^*.
  saml_provider.expires_at
    string    **Definition**
    Time when the SAML identity provider expires.
    
    **Range**
    N/A
  saml_provider.name
    string    **Definition**
    Name of the SAML identity provider.
    
    **Range**
    The value must contain 1 to 64 characters, including only letters, digits, underscores (_), and hyphens (-).
  saml_provider.private_keys
    array    **Definition**
    Private key used to decrypt SAML assertions.
    
    **Range**
    N/A
  saml_provider.private_keys.key_id
    string    **Definition**
    ID of the private key for decrypting SAML assertions.
    
    **Range**
    N/A
  saml_provider.private_keys.timestamp
    string    **Definition**
    Time when the private key for decrypting SAML assertions was uploaded. The value must comply with the ISO 8601 format.
    
    **Range**
    N/A
  saml_provider.provider_id
    string    **Definition**
    ID of the SAML identity provider.
    
    **Range**
    The value must contain 1 to 64 characters, including only letters, digits, and hyphens (-).
  saml_provider.saml_metadata_document
    string    **Definition**
    XML document of an IdP that supports SAML 2.0.
    
    **Range**
    Length range: 1,000 to 512,000.
  saml_provider.tags
    array    **Definition**
    List of custom tags.
    
    **Range**
    The array length is not involved.
  saml_provider.tags.tag_key
    string    **Definition**
    Tag key.
    
    **Range**
    The value can contain 1 to 64 characters, including letters, digits, spaces, and the following special characters: _.:=+-@. The value cannot start or end with a space or start with **_sys_**.
  saml_provider.tags.tag_value
    string    **Definition**
    Tag value.
    
    **Range**
    The value can contain 0 to 128 characters, including letters, digits, spaces, and the following special characters: _.:/=+-@. It can also be an empty string.
  saml_provider.urn
    string    **Definition**
    Uniform resource name.
    
    **Range**
    The value must contain 16 to 1,500 characters, including letters, digits, slashes (/), equal signs (=), underscores (_), colons (:), and hyphens (-).
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "saml_provider": {
    "assertion_encryption_mode": "Required",
    "created_at": "string",
    "description": "string",
    "expires_at": "string",
    "name": "string",
    "private_keys": [
      {
        "key_id": "string",
        "timestamp": "string"
      }
    ],
    "provider_id": "string",
    "saml_metadata_document": "string",
    "tags": [
      {
        "tag_key": "string",
        "tag_value": "string"
      }
    ],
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

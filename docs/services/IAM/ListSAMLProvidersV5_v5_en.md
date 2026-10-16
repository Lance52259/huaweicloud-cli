# ListSAMLProvidersV5

This API is used to query the list of all SAML 2.0 IdPs.

- Service: IAM (IAM)
- API Version: v5
- Request: `GET /v5/saml-providers`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --limit
    optional    integer    query    Number of records displayed on each page. The value ranges from 1 to 200. The default value is 100.
  --marker
    optional    string    query    Pagination marker. The value contains 4 to 400 characters, including only letters, digits, and the following special characters: +/=-_
```

## Examples

```bash
hcloud IAM ListSAMLProvidersV5/v5 --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  page_info
    object    **Definition**
    Pagination information.
    
    **Range**
    N/A
  page_info.current_count
    integer    **Definition**
    Number of records returned on this page.
    
    **Range**
    N/A
  page_info.next_marker
    string    **Definition**
    If this parameter is returned, there are subsequent items that are not displayed in the current response body. Use this value as the pagination marker for the next request to obtain information in the next page. Call this API repeatedly until this field is not returned.
    
    **Range**
    N/A
  saml_providers
    array    **Definition**
    SAML provider.
    
    **Range**
    N/A
  saml_providers.assertion_encryption_mode
    string    **Definition**
    Encryption settings of the SAML identity provider.
    
    **Range**
    The value can be "Required" or "Allowed".
  saml_providers.created_at
    string    **Definition**
    Time when the SAML identity provider was created.
    
    **Range**
    N/A
  saml_providers.description
    string    **Definition**
    Description of an identity provider.
    
    **Range**
    The value cannot contain the following special characters: @#%&<>\$^*.
  saml_providers.expires_at
    string    **Definition**
    Time when the SAML identity provider expires.
    
    **Range**
    N/A
  saml_providers.name
    string    **Definition**
    Name of the SAML identity provider.
    
    **Range**
    The value must contain 1 to 64 characters, including only letters, digits, underscores (_), and hyphens (-).
  saml_providers.private_keys
    array    **Definition**
    Private key used to decrypt SAML assertions.
    
    **Range**
    N/A
  saml_providers.private_keys.key_id
    string    **Definition**
    ID of the private key for decrypting SAML assertions.
    
    **Range**
    N/A
  saml_providers.private_keys.timestamp
    string    **Definition**
    Time when the private key for decrypting SAML assertions was uploaded. The value must comply with the ISO 8601 format.
    
    **Range**
    N/A
  saml_providers.provider_id
    string    **Definition**
    ID of the SAML identity provider.
    
    **Range**
    The value must contain 1 to 64 characters, including only letters, digits, and hyphens (-).
  saml_providers.saml_metadata_document
    string    **Definition**
    XML document of an IdP that supports SAML 2.0.
    
    **Range**
    Length range: 1,000 to 512,000.
  saml_providers.urn
    string    **Definition**
    Uniform resource name.
    
    **Range**
    The value must contain 16 to 1,500 characters, including letters, digits, slashes (/), equal signs (=), underscores (_), colons (:), and hyphens (-).
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "page_info": {
    "current_count": 0,
    "next_marker": "string"
  },
  "saml_providers": [
    {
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
      "urn": "string"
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

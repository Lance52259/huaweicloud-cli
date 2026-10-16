# ListOIDCProvidersV5

This interface is used to query the IdP list of all OpenID Connect (OIDC).

- Service: IAM (IAM)
- API Version: v5
- Request: `GET /v5/oidc-providers`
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
hcloud IAM ListOIDCProvidersV5/v5 --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  oidc_providers
    array    **Definition**
    List of OIDC providers.
    
    **Range**
    N/A
  oidc_providers.client_ids
    array    **Definition**
    List of client IDs.
    
    **Range**
    The array contains 1 to 100 elements. Each element contains 1 to 255 characters.
  oidc_providers.created_at
    string    **Definition**
    Time when a provider was created.
    
    **Range**
    N/A
  oidc_providers.description
    string    **Definition**
    Description of an identity provider.
    
    **Range**
    The value can contain a maximum of 255 characters and cannot contain the following special characters: @#%&<>\$^*.
  oidc_providers.name
    string    **Definition**
    Name of an OIDC identity provider.
    
    **Range**
    The value must contain 1 to 64 characters, including only letters, digits, underscores (_), and hyphens (-).
  oidc_providers.provider_id
    string    **Definition**
    ID of an OIDC identity provider.
    
    **Range**
    The value must contain 1 to 64 characters, including only letters, digits, and hyphens (-).
  oidc_providers.thumbprints
    array    **Definition**
    List of server certificate fingerprints of an OIDC identity provider.
    
    **Range**
    The array contains 1 to 5 elements. Each element contains 64 characters, including letters and digits.
  oidc_providers.url
    string    **Definition**
    URL of an OIDC identity provider.
    
    **Range**
    The value can contain 1 to 255 characters.
  oidc_providers.urn
    string    **Definition**
    Uniform resource name.
    
    **Range**
    The value can contain 16 to 1,500 characters, including only letters, digits, and the following special characters: /=_:-.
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
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "oidc_providers": [
    {
      "client_ids": [
        "string"
      ],
      "created_at": "string",
      "description": "string",
      "name": "string",
      "provider_id": "string",
      "thumbprints": [
        "string"
      ],
      "url": "string",
      "urn": "string"
    }
  ],
  "page_info": {
    "current_count": 0,
    "next_marker": "string"
  }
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

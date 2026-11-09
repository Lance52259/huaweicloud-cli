# ListApplicationProviders

This API is used to list application providers. This API can be called only from the organization's management account or from a delegated administrator account of a cloud service.

- Service: IdentityCenter (IdentityCenter)
- API Version: v1
- Request: `GET /v1/application-providers`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Security-Token
    optional    string    header    Security token (session token) of your temporary security credentials. If a temporary security credential is used, this header is required.
  --limit
    optional    integer    query    Maximum number of results returned for each request.
  --marker
    optional    string    query    Pagination marker.
```

## Examples

```bash
hcloud IdentityCenter ListApplicationProviders --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  application_providers.[N].application_provider_urn
    string    Application provider URN.
  application_providers.[N].display_data
    string    Display information of an application provider.
  application_providers.[N].display_data.description
    string    Description of an application provider.
  application_providers.[N].display_data.display_name
    string    Display name of an application provider.
  application_providers.[N].display_data.icon_url
    string    Icon of an application provider.
  application_providers.[N].federation_protocol
    string    Supported protocols.
  application_providers.[N].application_provider_id
    string    Application provider ID.
  page_info
    string    Pagination information.
  page_info.next_marker
    string    If present, more output is available than that included in the current response. To get the next part of the output, use this value in the request parameter in a subsequent call to the same API. You should repeat calling until the **next_marker** parameter is null in a response.
  page_info.current_count
    integer    Number of items returned on this page.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "application_providers": [
    {
      "application_provider_id": "app-xxxxxx",
      "application_provider_urn": "IdentityCenter::x-xxxxx",
      "display_data": {
        "description": "description",
        "display_name": "custom-saml"
      },
      "federation_protocol": "SAML"
    }
  ],
  "page_info": {
    "current_count": 1,
    "next_marker": null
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

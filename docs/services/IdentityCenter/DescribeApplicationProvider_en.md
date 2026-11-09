# DescribeApplicationProvider

This API is used to query application provider details. This API can be called only from the organization's management account or from a delegated administrator account of a cloud service.

- Service: IdentityCenter (IdentityCenter)
- API Version: v1
- Request: `GET /v1/application-providers/{{application_provider_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Security-Token
    optional    string    header    Security token (session token) of your temporary security credentials. If a temporary security credential is used, this header is required.
  --application_provider_id
    required    string    path    Application provider ID.
```

## Examples

```bash
hcloud IdentityCenter DescribeApplicationProvider --cli-profile=profileName --application_provider_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  application_provider_urn
    string    Application provider URN.
  display_data
    string    Display information of an application provider.
  display_data.description
    string    Description of an application provider.
  display_data.display_name
    string    Display name of an application provider.
  display_data.icon_url
    string    Icon of an application provider.
  federation_protocol
    string    Supported protocols.
  application_provider_id
    string    Application provider ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "application_provider_id": "app-xxxxxxx",
  "application_provider_urn": "IdentityCenter::x-xxxxx",
  "display_data": {
    "description": "description",
    "display_name": "custom-saml"
  },
  "federation_protocol": "SAML"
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

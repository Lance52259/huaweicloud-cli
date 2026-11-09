# GetSpConfigurationForDirectory

This API is used to query service provider configurations. This API can be called only from the organization's management account or from a delegated administrator account of a cloud service.

- Service: IdentityCenterStore (IdentityCenterStore)
- API Version: v1
- Request: `GET /v1/identity-stores/{{identity_store_id}}/sp-config`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Security-Token
    optional    string    header    Security token (session token) of your temporary security credentials. If a temporary security credential is used, this header is required.
  --identity_store_id
    required    string    path    Globally unique ID of an identity source.
```

## Examples

```bash
hcloud IdentityCenterStore GetSpConfigurationForDirectory --cli-profile=profileName --identity_store_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  sp_oidc_config
    string    OIDC configuration of a service provider.
  sp_oidc_config.redirect_url
    string    Redirection address.
  sp_saml_config
    string    SAML configuration of a service provider.
  sp_saml_config.acs_url
    string    Response address of a service provider's assertion.
  sp_saml_config.issuer
    string    Service provider issuer.
  sp_saml_config.metadata
    string    Service provider metadata.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "sp_oidc_config": {
    "redirect_url": "https://cn-north-4.signin.huaweicloud.com/platform/oauth2/callback/xxxxx"
  },
  "sp_saml_config": {
    "acs_url": "https://cn-north-4-signin.huaweicloud.com/v1/platform/saml/acs/xxxxx",
    "issuer": "https://cn-north-4.signin.huaweicloud.com/platform/saml/xxxxx",
    "metadata": "\u003c?xml version=\"1.0\" encoding=\"UTF-8\"?\u003e\u003cmd:EntityDescriptor xmlns:md=\"urn:oasis:names:tc:SAML:2.0:metadata\" entityID=\"https:xxxxxx\"\u003exxxxx\u003c/md:EntityDescriptor\u003e"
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

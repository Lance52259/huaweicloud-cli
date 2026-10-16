# CreateExternalIdPConfigurationForDirectory

This API is used to create configurations for an external identity provider. This API can be called only from the organization's management account or from a delegated administrator account of a cloud service.

- Service: IdentityCenterStore (IdentityCenterStore)
- API Version: v1
- Request: `POST /v1/identity-stores/{{identity_store_id}}/external-idp`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Security-Token
    optional    string    header    Security token (session token) of your temporary security credentials. If a temporary security credential is used, this header is required.
  --identity_store_id
    required    string    path    Globally unique ID of an identity source.
  --idp_certificate
    optional    string    body    Identity provider certificate, which is used together with the identity provider's SAML configuration.
  --idp_saml_config.entity_id
    optional    string    body    Issuer ID of an identity provider.
  --idp_saml_config.login_url
    optional    string    body    Login link of an identity provider.
  --idp_saml_metadata
    optional    string    body    SAML metadata of an identity provider. Either the SAML settings or the SAML metadata of an identity provider must be configured.
```

## Examples

1. Run `hcloud IdentityCenterStore CreateExternalIdPConfigurationForDirectory --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IdentityCenterStore CreateExternalIdPConfigurationForDirectory --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "idp_certificate": "value",
    "idp_saml_config": {
      "entity_id": "value",
      "login_url": "value"
    },
    "idp_saml_metadata": "value"
  },
  "path": {
    "identity_store_id": "value"
  }
}
```

```bash
hcloud IdentityCenterStore CreateExternalIdPConfigurationForDirectory --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "hws_sp_saml_config": {
    "acs_url": "https://cn-north-4-signin.huaweicloud.com/v1/platform/saml/acs/xxxxxxx",
    "issuer": "https://cn-north-4.signin.huaweicloud.com/platform/saml/xxxxxx",
    "metadata": "\u003c?xml version=\"1.0\" encoding=\"UTF-8\"?\u003exxxxxxx\u003c/md:EntityDescriptor\u003e"
  },
  "idp_certificate_id": "553523a6-ebde-4570-xxxxxxx",
  "idp_certificate_ids": [
    "553523a6-ebde-4570-xxxxxxx"
  ],
  "idp_id": "a48e3f1b-59f8-4b8f-xxxxxxx"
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

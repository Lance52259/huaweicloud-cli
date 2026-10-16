# ListExternalIdPConfigurationsForDirectory

This API is used to query configurations for an external identity provider. This API can be called only from the organization's management account or from a delegated administrator account of a cloud service.

- Service: IdentityCenterStore (IdentityCenterStore)
- API Version: v1
- Request: `GET /v1/identity-stores/{{identity_store_id}}/external-idp`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Security-Token
    optional    string    header    Security token (session token) of your temporary security credentials. If a temporary security credential is used, this header is required.
  --identity_store_id
    required    string    path    Globally unique ID of an identity source.
```

## Examples

```bash
hcloud IdentityCenterStore ListExternalIdPConfigurationsForDirectory --cli-profile=profileName --identity_store_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "associations": [
    {
      "idp_certificate_ids": [
        {
          "certificate_id": "553523a6-ebde-4570-9409-xxxxxx",
          "status": "ACTIVE"
        }
      ],
      "idp_id": "a48e3f1b-59f8-4b8f-9944-795xxx",
      "idp_saml_config": {
        "entity_id": "https://sts.windows.net/36118e7b-55b4-4a70-8d9f-xxxxx/",
        "login_url": "https://login.microsoftonline.com/36118e7b-55b4-4a70-xxxxxx/saml2",
        "want_request_signed": false
      },
      "is_enabled": true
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

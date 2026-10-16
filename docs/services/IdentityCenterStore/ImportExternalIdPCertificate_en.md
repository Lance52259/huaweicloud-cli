# ImportExternalIdPCertificate

This API is used to import external identity provider certificates. This API can be called only from the organization's management account or from a delegated administrator account of a cloud service.

- Service: IdentityCenterStore (IdentityCenterStore)
- API Version: v1
- Request: `POST /v1/identity-stores/{{identity_store_id}}/external-idp/{{idp_id}}/certificate`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Security-Token
    optional    string    header    Security token (session token) of your temporary security credentials. If a temporary security credential is used, this header is required.
  --identity_store_id
    required    string    path    Globally unique ID of an identity source.
  --idp_id
    required    string    path    Globally unique ID of an external identity provider.
  --certificate_use
    required    string    body    Usage of an identity provider certificate. Currently, only signature is supported.
  --x509_certificate_in_pem
    required    string    body    Identity provider certificate content in the PEM format.
```

## Examples

1. Run `hcloud IdentityCenterStore ImportExternalIdPCertificate --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IdentityCenterStore ImportExternalIdPCertificate --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "certificate_use": "value",
    "x509_certificate_in_pem": "value"
  },
  "path": {
    "identity_store_id": "value",
    "idp_id": "value"
  }
}
```

```bash
hcloud IdentityCenterStore ImportExternalIdPCertificate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "certificate_id": "cef00a42-28a6-4218-a137-xxxxxxxx"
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

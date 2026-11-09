# CreateSpCertificate

This API is used to create a SAML signing certificate for a service provider. This API can be called only from the organization's management account or from a delegated administrator account of a cloud service.

- Service: IdentityCenterStore (IdentityCenterStore)
- API Version: v1
- Request: `POST /v1/identity-stores/{{identity_store_id}}/saml-certificates`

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
hcloud IdentityCenterStore CreateSpCertificate --cli-profile=profileName --identity_store_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  certificate_id
    string    Certificate ID.
  x509certificate
    string    X.509 certificate.
  algorithm
    string    Signature algorithm.
  expiry_date
    integer    Certificate expiration timestamp.
  state
    string    Certificate activation status.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "algorithm": "SHA256withRSA",
  "certificate_id": "cer-89a0723d-fdfd-40cb-9fb6-14xxxx",
  "expiry_date": 2069798400000,
  "state": "INACTIVE",
  "x509certificate": "-----BEGIN CERTIFICATE-----\r\nMIIEzDCCAzSgAwIBAg*******************OrPhEc=\r\n-----END CERTIFICATE-----"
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

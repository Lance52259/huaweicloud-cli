# ListExternalIdPCertificates

This API is used to list certificates of an external identity provider. This API can be called only from the organization's management account or from a delegated administrator account of a cloud service.

- Service: IdentityCenterStore (IdentityCenterStore)
- API Version: v1
- Request: `GET /v1/identity-stores/{{identity_store_id}}/external-idp/{{idp_id}}/certificate`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Security-Token
    optional    string    header    Security token (session token) of your temporary security credentials. If a temporary security credential is used, this header is required.
  --identity_store_id
    required    string    path    Globally unique ID of an identity source.
  --idp_id
    required    string    path    Globally unique ID of an external identity provider.
```

## Examples

```bash
hcloud IdentityCenterStore ListExternalIdPCertificates --cli-profile=profileName --identity_store_id=value --idp_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  idp_certificates.[N].certificate_id
    string    Globally unique ID of a certificate.
  idp_certificates.[N].issuer_name
    string    Issuer of an identity provider.
  idp_certificates.[N].not_after
    number    Certificate validity period.
  idp_certificates.[N].not_before
    number    Certificate validity period.
  idp_certificates.[N].public_key
    string    Certificate public key.
  idp_certificates.[N].serial_number
    number    Certificate SN.
  idp_certificates.[N].serial_number_string
    string    Certificate SN text.
  idp_certificates.[N].signature_algorithm_name
    string    Signature algorithm.
  idp_certificates.[N].subject_name
    string    Subject
  idp_certificates.[N].version
    number    Version.
  idp_certificates.[N].x509_Certificate_in_pem
    string    X.509 certificate.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "idp_certificates": [
    {
      "certificate_id": "47e2272e-7dc9-4dd0-880b-9exxxxxx",
      "issuer_name": "CN=Microsoft Azure Federated SSO Certificate",
      "not_after": 1799587006000,
      "not_before": 1704892606000,
      "public_key": "your public key",
      "serial_number": 1.0778418080746175e+38,
      "serial_number_string": "107784180807461748442456173960326386288",
      "signature_algorithm_name": "SHA256withRSA",
      "subject_name": "CN=Microsoft Azure Federated SSO Certificate",
      "version": 3,
      "x509_Certificate_in_pem": "X509 Certificate"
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

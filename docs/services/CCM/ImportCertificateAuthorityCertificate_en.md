# ImportCertificateAuthorityCertificate

This API is used to import a CA certificate. To use this API, the following conditions must be met: 
  - (1) A subordinate CA must be in the "PENDING" state.
 - (2) The imported certificate body must meet the following requirements: 
      - a. The certificate signing request must be exported from the PCA system when the certificate is issued.
     - b. The completed certificate chain must be imported if you need to export a complete certificate chain later.
    - c. The certificate body and chain must be in PEM format.

- Service: CCM (CCM)
- API Version: v1
- Request: `POST /v1/private-certificate-authorities/{{ca_id}}/import`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --ca_id
    required    string    path    ID of the CA certificate you want to import.
  --certificate
    required    string    body    Certificate content
  --certificate_chain
    optional    string    body    Certificate chain content
```

## Examples

```bash
hcloud CCM ImportCertificateAuthorityCertificate --cli-profile=profileName --ca_id=value --certificate=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Error response example (HTTP 400)

```json
{
  "error_code": "PCA.XXX",
  "error_msg": "XXX"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "PCA.XXX",
  "error_msg": "XXX"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "PCA.XXX",
  "error_msg": "XXX"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "PCA.XXX",
  "error_msg": "XXX"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "PCA.XXX",
  "error_msg": "XXX"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

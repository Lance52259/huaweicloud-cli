# ShowCertificateAuthorityQuota

This API is used to query the CA quota.

- Service: CCM (CCM)
- API Version: v1
- Request: `GET /v1/private-certificate-authorities/quotas`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
```

## Examples

```bash
hcloud CCM ShowCertificateAuthorityQuota --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  quotas.resources.[N].type
    string    Certificate type. 
     - **CERTIFICATE_AUTHORITY**: CA certificate.
     - **CERTIFICATE**: private certificate.
  quotas.resources.[N].used
    integer    Used quota
  quotas.resources.[N].quota
    integer    Total quota. 
      - **CERTIFICATE_AUTHORITY**: **100** is specified in the current system.
      - **CERTIFICATE**: **100000** is specified in the current system.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "quotas": {
    "resources": [
      {
        "quota": 100,
        "type": "CERTIFICATE_AUTHORITY",
        "used": 25
      }
    ]
  }
}
```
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

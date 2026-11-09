# CreateApplicationInstanceCertificate

This API is used to create an application instance certificate. This API can be called only from the organization's management account or from a delegated administrator account of a cloud service.

- Service: IdentityCenter (IdentityCenter)
- API Version: v1
- Request: `POST /v1/instances/{{instance_id}}/application-instances/{{application_instance_id}}/certificates`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Security-Token
    optional    string    header    Security token (session token) of your temporary security credentials. If a temporary security credential is used, this header is required.
  --application_instance_id
    required    string    path    Application instance ID. Its prefix is **app-ins-**.
  --instance_id
    required    string    path    Globally unique ID of an IAM Identity Center instance.
```

## Examples

```bash
hcloud IdentityCenter CreateApplicationInstanceCertificate --cli-profile=profileName --application_instance_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  application_instance_certificate
    string    Application certificate.
  application_instance_certificate.algorithm
    string    Certificate generation algorithm.
  application_instance_certificate.certificate
    string    Application certificate.
  application_instance_certificate.certificate_id
    string    Application certificate ID.
  application_instance_certificate.expiry_date
    integer    Certificate expiration time.
  application_instance_certificate.status
    string    Certificate status.
  application_instance_certificate.key_size
    string    Key size.
  application_instance_certificate.issue_date
    integer    Certificate generation time.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "application_instance_certificate": {
    "algorithm": "SHA256withRSA",
    "certificate": "-----BEGIN CERTIFICATE-----\r\nMIIEyzCC*****MLlQxBvg==\r\n-----END CERTIFICATE-----",
    "certificate_id": "cer-4d47a100-0144-492d-8aa5-9460c6aadc55",
    "expiry_date": 1912291200000,
    "issue_date": 1754548061000,
    "key_size": "3072",
    "status": "INACTIVE"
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
### Error response example (HTTP 409)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

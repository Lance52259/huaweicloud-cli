# ShowCertificate

This API is used to query details about a certificate.

- Service: SCM (SCM)
- API Version: v3
- Request: `GET /v3/scm/certificates/{{certificate_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --certificate_id
    required    string    path    Certificate ID.
```

## Examples

```bash
hcloud SCM ShowCertificate --cli-profile=profileName --certificate_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Certificate ID.
  status
    string    Certificate status. The options are:
    - **PAID**: The certificate has been paid and needs to be applied for from the CA.
    - **ISSUED**: The certificate has been issued.
    - **CHECKING**: The certificate application is being reviewed.
    - **CANCELCHECKING**: The certificate application cancellation is being reviewed.
    - **UNPASSED**: The certificate application fails.
    - **EXPIRED**: The certificate has expired.
    - **REVOKING**: The certificate revocation application is being reviewed.
    - **REVOKED**: The certificate has been revoked.
    - **UPLOAD**: The certificate is being managed.
    - **SUPPLEMENTCHECKING**: Additional domain names to be added for a multi-domain certificate are being reviewed.
    - **CANCELSUPPLEMENTING**: The cancellation on additional domain names to be added is being reviewed.
  order_id
    string    Order ID.
  name
    string    Certificate name.
  type
    string    Certificate type. The options are:
    **DV_SSL_CERT**, **DV_SSL_CERT_BASIC**, **EV_SSL_CERT**,
    **EV_SSL_CERT_PRO**, **OV_SSL_CERT**, or **OV_SSL_CERT_PRO**
  brand
    string    Certificate authority. The options are:
    **GLOBALSIGN**, **SYMANTEC**, **GEOTRUST**, or **CFCA**
  push_support
    string    Whether a certificate can be pushed.
  revoke_reason
    string    Reason for certificate revocation.
  signature_algorithm
    string    Signature algorithm.
  issue_time
    string    Time when the certificate was issued. If no valid value is obtained, this parameter is left blank.
  not_before
    string    Time when the certificate takes effect. If no valid value is obtained, this parameter is left blank.
  not_after
    string    Time when the certificate becomes invalid. If no valid value is obtained, this parameter is left blank.
  validity_period
    integer    Certificate validity period, in months. [CCM provides a solution for purchasing certificates with a multi-year validity period. This multi-year certificate takes effect by adding multiple SSL certificates with a validity period of one year. For example, a certificate with three years' validity period contains three SSL certificates with one-year validity period and the same specifications. The system automatically applies for a second certificate based on the information about the first certificate 30 days before the first certificate expires.] (tag:hws)
  validation_method
    string    Domain ownership verification method. The value can be DNS, FILE, or EMAIL.
  domain_type
    string    Domain name type. The options are as follows:
    - **SINGLE_DOMAIN**: Single domain names
    - **WILDCARD**: Wildcard domain names
    - **MULTI_DOMAIN**: Multiple domain names
  multi_domain_type
    string    Multi-domain name type. The options are as follows:
    - primary_single: primary single domain name
    - primary_wildcard: primary wildcard domain name
  domain
    string    Domain name bound to a certificate.
  sans
    string    Additional domain name associated with the certificate
  domain_count
    integer    Number of domain names can be bound to a certificate.
  wildcard_count
    integer    Number of additional domain names can be bound to a certificate.
  fingerprint
    string    SHA-1 certificate fingerprint
  shared
    boolean    Shared resource or not
  application_info.country
    string    Country or region.
  application_info.company_name
    string    Company name.
  application_info.company_province
    string    State/Province
  application_info.company_city
    string    City where a company is located.
  application_info.applicant_name
    string    Applicant name.
  application_info.applicant_phone
    string    Phone number of an applicant.
  application_info.applicant_email
    string    Email of an applicant.
  application_info.contact_name
    string    Name of a technical contact.
  application_info.contact_phone
    string    Phone number of the technical contact.
  application_info.contact_email
    string    Email of a technical contact.
  description
    string    Certificate description.
  enterprise_project_id
    string    Enterprise project ID. The default value is **0**.
    For users who have enabled the enterprise project function, this value indicates that resources are in the default enterprise project.
    For users who have not enabled the enterprise project function, this value indicates that resources are not in the default enterprise project.
  authentification.[N].record_name
    string    Name of a domain ownership verification value.
  authentification.[N].record_type
    string    Type of the domain name verification value.
  authentification.[N].record_value
    string    Domain verification value.
  authentification.[N].domain
    string    Domain name mapping to the verification value
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "authentification": [
    {
      "domain": "hosting-*****.test.cn",
      "record_name": "_dnsauth.hosting-****.test.cn",
      "record_type": "TXT",
      "record_value": "201801040000001ytm4q************cd8p7eg9ktlwfsord"
    }
  ],
  "brand": "SYMANTEC",
  "domain": "hosting-******.test.cn",
  "domain_count": 1,
  "domain_type": "SINGLE_DOMAIN",
  "enterprise_project_id": "0",
  "fingerprint": "185d687de3f44f2249d0e0f084efccb56b7c2cbe",
  "id": "scs1590053258704",
  "issue_time": null,
  "multi_domain_type": null,
  "name": "scm-testing",
  "not_after": null,
  "not_before": null,
  "order_id": "CS20052117270N7V9",
  "push_support": "OFF",
  "revoke_reason": null,
  "sans": null,
  "signature_algorithm": null,
  "status": "CHECKING_DOMAIN",
  "type": "DV_SSL_CERT",
  "validation_method": "DNS",
  "validity_period": 12,
  "wildcard_count": 0
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "SCM.XXX",
  "error_msg": "XXX"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "SCM.XXX",
  "error_msg": "XXX"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "SCM.XXX",
  "error_msg": "XXX"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

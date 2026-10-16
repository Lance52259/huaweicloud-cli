# ApplyCertificate

This API is used to apply for a certificate.

- Service: SCM (SCM)
- API Version: v3
- Request: `POST /v3/scm/certificates/{{certificate_id}}/apply`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --certificate_id
    required    string    path    Certificate ID.
  --agree_privacy_protection
    required    boolean    body    Whether to agree with the privacy agreement. You can submit your certificate application only when this parameter is set to true.
    - true: Agree to the privacy agreement.
    - false: Disagree with the privacy agreement.
  --applicant_email
    required    string    body    Email of an applicant. Example: example@huawei.com
  --applicant_name
    required    string    body    Applicant name. Enter 4 to 100 characters. Only letters, digits, underscores (_), hyphens (-), periods (.), brackets, spaces, and commas (,) are allowed.
  --applicant_phone
    required    string    body    Phone number of an applicant. Example: 13212345678
  --domain
    required    string    body    Domain name bound to a certificate.
    - If you purchase a single-domain or wildcard-domain certificate, enter a single domain name or wildcard domain name.
    - If you purchase a multi-domain certificate, you need to select a domain name as the primary domain name.
    Example: www.example.com
  --domain_method
    required    string    body    Domain name verification method.
    - DNS: You need to verify the domain ownership by resolving a specific DNS record on the domain name management platform.
    - File: You need to create a specified file on the server to verify your ownership of the domain.
    - Email: You can click the link and follow the directions in the email to verify ownership of the domain.
    For DV and basic DV certificates (GeoTrust entry-level SSL certificates and DigiCert free SSL certificates), DNS is supported for verification by default.
    IP address (public IP address) certificates can be verified only by files. File verification is supported by only IP address certificates.
  --auto_dns_auth
    optional    boolean    body    Whether to push DNS authentication information to Huawei Cloud DNS.
    - true: Push
    - false: No push
  --ca_hash_algorithm
    optional    string    body    signature.Geo OV certificate required.
    - DEFAULT
    - SHA-256
  --company_city
    optional    string    body    City where the company is located. This parameter is mandatory for OV and EV certificates. The value contains 0 to 63 characters.
  --company_name
    optional    string    body    Company name. This parameter is mandatory for OV and EV certificates. The value contains 0 to 63 characters.
  --company_province
    optional    string    body    Province where the company is located. This parameter is mandatory for OV and EV certificates. The value contains 0 to 63 characters.
  --company_unit
    optional    string    body    Department name. The value contains 0 to 63 characters.
  --contact_email
    optional    string    body    Email of a technical contact. Example: example@huawei.com
  --contact_name
    optional    string    body    Technical contact name. The value contains 0 to 63 characters.
  --contact_phone
    optional    string    body    Phone number of the technical contact. Example: 13212345678
  --country
    optional    string    body    Country code, which is mandatory for OV and EV certificates. The value must comply with the regular expression **[A-Za-z]{2}**.
  --csr
    optional    string    body    Certificate CSR string, which must match the domain name.
  --key_algorithm
    optional    string    body    Key algorithm. The default value is RSA_2048.
  --sans
    optional    string    body    Additional domain name associated with a multi-domain certificate.
    This value is required only when the purchased certificate is a multi-domain certificate and the quota of additional domain names can be increased.
    Use semicolons (;) to separate multiple domain names.
    Example: www.example.com;www.example1.com;www.example2.com
```

## Examples

1. Run `hcloud SCM ApplyCertificate --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SCM ApplyCertificate --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "agree_privacy_protection": true,
    "applicant_email": "value",
    "applicant_name": "value",
    "applicant_phone": "value",
    "auto_dns_auth": true,
    "ca_hash_algorithm": "value",
    "company_city": "value",
    "company_name": "value",
    "company_province": "value",
    "company_unit": "value",
    "contact_email": "value",
    "contact_name": "value",
    "contact_phone": "value",
    "country": "value",
    "csr": "value",
    "domain": "value",
    "domain_method": "value",
    "key_algorithm": "value",
    "sans": "value"
  },
  "path": {
    "certificate_id": "value"
  }
}
```

```bash
hcloud SCM ApplyCertificate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  request_info
    string    Request result.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "request_info": "success"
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

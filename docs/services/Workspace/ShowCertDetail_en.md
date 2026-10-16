# ShowCertDetail

Queries details about a CA certificate.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/certmanager/private-certificate-authorities/{{cert_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cert_id
    required    string    path    Certificate ID.
```

## Examples

```bash
hcloud Workspace ShowCertDetail --cli-profile=profileName --project_id=value --cert_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  cert_id
    string    Certificate ID.
  serial_number
    string    Serial number.
  type
    string    Certificate type.
  apply
    string    Certificate application scope.
  distinguished_name.common_name
    string    CA name.
  distinguished_name.country
    string    Country or region.
  distinguished_name.state
    string    Province or state.
  distinguished_name.locality
    string    City.
  distinguished_name.organization
    string    Company name.
  distinguished_name.organizational_unit
    string    Department name.
  key_algorithm
    string    RSA algorithm for generating key pairs, either **RSA-2048** or **RSA-3072**.
  signature_algorithm
    string    Signature hash algorithm, either **SHA-256** or **SHA-512**.
  not_before
    string    Effective time.
  not_after
    string    Expiration time.
  status
    string    Certificate status, which can be **DISABLE**, **ENABLE**, **EXPIRED**, or **DELETE**.
  pem_code
    string    PEM code of the certificate.
  issuer_name
    string    Issuer name.
  crl_configuration.enable
    boolean    Whether to enable the CRL configuration.
  crl_configuration.type
    string    CRL configuration type, either **SYSTEM** or **CUSTOMIZE**.
  crl_configuration.crl_url
    string    Enter a value manually when you want to customize it.
  crl_configuration.valid_day
    integer    Update cycle.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "apply": "VIRTUAL_SMART_CARD",
  "cert_id": "f8bc69a2c3284a19ad647df12741f09c",
  "crl_configuration": {
    "crl_url": "ldap:///CN=hcfactory-AD01-HCFACTORY-CA,CN=AD01-hcfactory,CN=CDP,CN=Public%20Key%20Services,CN=Services,CN=Configuration,DC=hcfactory,DC=huawei,DC=com?certificateRevocationList?base?objectClass=cRLDistributionPoint",
    "enable": true,
    "type": "SYSTEM",
    "valid_day": 3650
  },
  "distinguished_name": {
    "common_name": "api_test",
    "country": "CN",
    "locality": "DongGuan",
    "organization": "Huawei",
    "organizational_unit": "Workspace",
    "state": "GuangDong"
  },
  "issuer_name": "C=CN,ST=SZ,O=Huawei Cloud Computing Technologies Co.\\, Ltd.,CN=urn:huawei:workspace",
  "key_algorithm": "RSA-3072",
  "not_after": "2025-08-01 00:00:00",
  "not_before": "2024-08-01 00:00:00",
  "pem_code": "",
  "serial_number": "string",
  "signature_algorithm": "SHA-256",
  "status": "ENABLE",
  "type": "ROOT, SUBORDINATE"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

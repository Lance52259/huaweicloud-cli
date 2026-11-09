# CreateCert

Creates a certificate.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/certmanager/private-certificate-authorities`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --crl_configuration.enable
    required    boolean    body    Whether to enable the CRL configuration.
  --crl_configuration.type
    required    string    body    CRL configuration type, either **SYSTEM** or **CUSTOMIZE**.
  --crl_configuration.valid_day
    required    integer    body    Update cycle.
  --distinguished_name.common_name
    required    string    body    CA name.
  --distinguished_name.country
    required    string    body    Country or region.
  --distinguished_name.locality
    required    string    body    City.
  --distinguished_name.organization
    required    string    body    Company name.
  --distinguished_name.organizational_unit
    required    string    body    Department name.
  --distinguished_name.state
    required    string    body    Province or state.
  --key_algorithm
    required    string    body    RSA algorithm for generating key pairs, either **RSA-2048** or **RSA-3072**.
  --signature_algorithm
    required    string    body    Signature hash algorithm, either **SHA-256** or **SHA-512**.
  --validity.type
    required    string    body    Time unit, which is **YEAR**.
  --validity.value
    required    integer    body    Time value.
  --crl_configuration.crl_url
    optional    string    body    Enter a value manually when you want to customize it.
  --validity.start_from
    optional    string    body    Certificate expiration time.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace CreateCert --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace CreateCert --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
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
    "key_algorithm": "RSA-3072",
    "signature_algorithm": "SHA-256",
    "validity": {
      "start_from": "string",
      "type": "YEAR",
      "value": 0
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace CreateCert --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

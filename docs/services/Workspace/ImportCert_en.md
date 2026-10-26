# ImportCert

Imports a CA certificate.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/certmanager/private-certificate-authorities/import`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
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
  --crl_configuration.crl_url
    optional    string    body    Enter a value manually when you want to customize it.
  --crl_configuration.enable
    optional    boolean    body    Whether to enable the CRL configuration.
  --crl_configuration.type
    optional    string    body    CRL configuration type, either **SYSTEM** or **CUSTOMIZE**.
  --crl_configuration.valid_day
    optional    integer    body    Update cycle.
  --pem_code
    optional    string    body    PEM of a certificate.
  --transaction_id
    optional    string    body    Transaction ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ImportCert --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ImportCert --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "crl_configuration": {
      "crl_url": "value",
      "enable": true,
      "type": "value",
      "valid_day": 1
    },
    "distinguished_name": {
      "common_name": "value",
      "country": "value",
      "locality": "value",
      "organization": "value",
      "organizational_unit": "value",
      "state": "value"
    },
    "key_algorithm": "value",
    "pem_code": "value",
    "transaction_id": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace ImportCert --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

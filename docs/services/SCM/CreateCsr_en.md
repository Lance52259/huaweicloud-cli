# CreateCsr

Create a CSR.

- Service: SCM (SCM)
- API Version: v3
- Request: `POST /v3/scm/csr`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_name
    required    string    body    Domain name bound to the CSR. If you want to use the CSR, ensure the domain name bound to a certificate contains the domain name set here.
  --name
    required    string    body    User-defined CSR name.
  --private_key_algo
    required    string    body    Private key algorithm. The value can be:
    - RSA_2048
    - RSA_3072
    - RSA_4096
    - EC_P256
    - EC_P384
    - SM2
  --usage
    required    string    body    CSR usage. The value can be:
    - PERSONAL: individual certificate
    - ENTERPRISE: enterprise certificate
  --company_city
    optional    string    body    City. This parameter is mandatory when usage is set to ENTERPRISE. Example: Beijing.
  --company_country
    optional    string    body    Country. This parameter is mandatory when usage is set to ENTERPRISE. Example value: CN.
  --company_name
    optional    string    body    Company name. This parameter is mandatory when usage is set to ENTERPRISE.
  --company_province
    optional    string    body    Province. This parameter is mandatory when usage is set to ENTERPRISE. Example: Beijing.
  --sans
    optional    string    body    Additional domain name bound to the CSR.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SCM CreateCsr --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SCM CreateCsr --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "company_city": "string",
    "company_country": "string",
    "company_name": "string",
    "company_province": "string",
    "domain_name": "string",
    "name": "string",
    "private_key_algo": "string",
    "sans": "string",
    "usage": "string"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SCM CreateCsr --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  id
    string    CSR ID.
  name
    string    User-defined CSR name.
  domain_name
    string    Domain name.
  sans
    string    Additional domain name bound to the CSR.
  private_key_algo
    string    Key algorithm type. The options are as follows:
    - RSA_2048
    - RSA_3072
    - RSA_4096
    - EC_P256
    - EC_P384
    - SM2
  usage
    string    CSR usage. The value can be:
    - PERSONAL: individual certificate
    - ENTERPRISE: enterprise certificate
  company_country
    string    Country. This parameter is mandatory when usage is set to ENTERPRISE.
  company_province
    string    Province. This parameter is mandatory when usage is set to ENTERPRISE.
  company_city
    string    City. This parameter is mandatory when usage is set to ENTERPRISE.
  company_name
    string    Company name. This parameter is mandatory when usage is set to ENTERPRISE.
  create_time
    integer    CSR creation time.
  update_time
    integer    CSR update time.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "company_city": "Beijing",
  "company_country": "CN",
  "company_name": "company",
  "company_province": "Beijing",
  "create_time": 1735804566545,
  "domain_name": "xxx.com",
  "id": "48e392628b0f47769e47d91acc7654a5",
  "name": "xxxx",
  "private_key_algo": "RSA_2048",
  "sans": "",
  "update_time": 1735804566545,
  "usage": "ENTERPRISE"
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

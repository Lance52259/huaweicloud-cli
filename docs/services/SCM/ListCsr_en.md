# ListCsr

Query the CSR list.

- Service: SCM (SCM)
- API Version: v3
- Request: `GET /v3/scm/csr`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --limit
    optional    integer    query    Number of certificate records on each page. The options are as follows:
    - **10**: 10 certificate records can be displayed on each page.
    - **20**: 20 certificate records can be displayed on each page.
    - **50**: 50 certificate records can be displayed on each page.
  --name
    optional    string    query    CSR name.
  --offset
    optional    integer    query    Offset.
  --private_key_algo
    optional    string    query    Key algorithm type. The value can be:
    - RSA_2048
    - RSA_3072
    - RSA_4096
    - EC_P256
    - EC_P384
    - SM2
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SCM ListCsr --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SCM ListCsr --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "limit": 1,
    "name": "value",
    "offset": 1,
    "private_key_algo": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SCM ListCsr --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  csr_list.[N].id
    string    CSR ID
  csr_list.[N].name
    string    CSR name
  csr_list.[N].csr
    string    CSR content
  csr_list.[N].domain_name
    string    Domain name bound to the CSR
  csr_list.[N].sans
    string    Additional domain name bound to the CSR
  csr_list.[N].private_key_algo
    string    Key algorithm
  csr_list.[N].usage
    string    CSR usage
  csr_list.[N].company_country
    string    Country
  csr_list.[N].company_province
    string    Province
  csr_list.[N].company_city
    string    City
  csr_list.[N].company_name
    string    Company name
  csr_list.[N].create_time
    integer    CSR creation time.
  csr_list.[N].update_time
    integer    CSR update time
  total
    integer    Number of CSRs.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "csr_list": [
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
  ],
  "total": 1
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

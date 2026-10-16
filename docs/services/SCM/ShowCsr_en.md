# ShowCsr

Query the CSR.

- Service: SCM (SCM)
- API Version: v3
- Request: `GET /v3/scm/csr/{{id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --id
    required    string    path    CSR ID.
```

## Examples

```bash
hcloud SCM ShowCsr --cli-profile=profileName --id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    CSR ID
  name
    string    CSR name
  csr
    string    CSR content
  domain_name
    string    Domain name bound to the CSR
  sans
    string    Additional domain name bound to the CSR
  private_key_algo
    string    Key algorithm
  usage
    string    CSR usage
  company_country
    string    Country
  company_province
    string    Province
  company_city
    string    City
  company_name
    string    Company name
  create_time
    integer    CSR creation time.
  update_time
    integer    CSR update time
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "company_city": "Beijing",
  "company_country": "CN",
  "company_name": "company",
  "company_province": "Beijing",
  "create_time": 1735804566545,
  "csr": "xxxx",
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

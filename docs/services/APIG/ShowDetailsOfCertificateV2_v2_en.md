# ShowDetailsOfCertificateV2

This API is used to query details about a certificate.

- Service: APIG (APIG)
- API Version: v2
- Request: `GET /v2/{{project_id}}/apigw/certificates/{{certificate_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --certificate_id
    required    string    path    Certificate ID.
```

## Examples

```bash
hcloud APIG ShowDetailsOfCertificateV2/v2 --cli-profile=profileName --project_id=value --certificate_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  algorithm_type
    string    Certificate algorithm type:
    - RSA
    - ECC
    - SM2
  common_name
    string    Domain name.
  create_time
    string    Creation time.
  id
    string    Certificate ID.
  instance_id
    string    Gateway ID.
    
    - If type is set to global, the default value is common.
    - If type is set to instance, a gateway ID is displayed.
  is_has_trusted_root_ca
    boolean    Whether a trusted root certificate (CA) exists. The value is true if trusted_root_ca exists in the bound certificate.
  name
    string    Certificate name.
  not_after
    string    Expiration time.
  project_id
    string    Project ID.
  san.[N]
    array<string>    SAN domain name.
  signature_algorithm
    string    Signature algorithm.
  type
    string    Certificate type.
    
    - global: Global certificate.
    - instance: Gateway certificate.
  update_time
    string    Update time.
  country.[N]
    array<string>    Country or region.
  issuer.[N]
    array<string>    Issuer.
  locality.[N]
    array<string>    City.
  not_before
    string    Effective time.
  organization.[N]
    array<string>    Company or organization.
  organizational_unit.[N]
    array<string>    Department.
  serial_number
    string    Serial number.
  state.[N]
    array<string>    State or province.
  version
    integer    Version.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "algorithm_type": "RSA",
  "common_name": "apigtest.example.com",
  "country": [
    "XX"
  ],
  "create_time": "2021-08-20T02:03:53Z",
  "id": "a27be832f2e9441c8127fe48e3b5ac67",
  "issuer": [
    "XXSSL Inc"
  ],
  "locality": [
    "XX"
  ],
  "name": "cert_demo",
  "not_after": "2031-08-16T06:36:13Z",
  "not_before": "2019-06-01T00:00:00Z",
  "organization": [
    "XX"
  ],
  "organizational_unit": [
    "IT"
  ],
  "san": [
    "apigtest.example.com",
    "*.san.com"
  ],
  "serial_number": "13010",
  "signature_algorithm": "SHA256-RSA",
  "state": [
    "XX"
  ],
  "update_time": "2021-08-20T02:03:53Z",
  "version": 3
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "APIG.2012",
  "error_msg": "Invalid parameter value,parameterName:domain_id. Please refer to the support documentation"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "APIG.1002",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "APIG.1005",
  "error_msg": "No permissions to request this method"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "APIG.3020",
  "error_msg": "The URL domain does not exist"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "APIG.9999",
  "error_msg": "System error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

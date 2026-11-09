# ShowDetailsOfDomainNameCertificateV2

This API is used to query the details of the certificate bound to a domain name.

- Service: APIG (APIG)
- API Version: v2
- Request: `GET /v2/{{project_id}}/apigw/instances/{{instance_id}}/api-groups/{{group_id}}/domains/{{domain_id}}/certificate/{{certificate_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --certificate_id
    required    string    path    Certificate ID.
  --domain_id
    required    string    path    Domain ID.
  --group_id
    required    string    path    API group ID.
  --instance_id
    required    string    path    Gateway ID, which can be obtained from the gateway information on the APIG console.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud APIG ShowDetailsOfDomainNameCertificateV2/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APIG ShowDetailsOfDomainNameCertificateV2/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "certificate_id": "value",
    "domain_id": "value",
    "group_id": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud APIG ShowDetailsOfDomainNameCertificateV2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  common_name
    string    Certificate domain name.
  country.[N]
    array<string>    Country or region.
  create_time
    string    Creation time.
  id
    string    Certificate ID.
  instance_id
    string    Gateway ID.
    
    - If type is set to global, the default value is common.
    - If type is set to instance, a gateway ID is displayed.
  issuer.[N]
    array<string>    Certificate issuer.
  locality.[N]
    array<string>    City.
  name
    string    Certificate name.
  not_after
    string    End time of the certificate validity period.
  not_before
    string    Start time of the certificate validity period.
  organization.[N]
    array<string>    Company or organization.
  organizational_unit.[N]
    array<string>    Department.
  project_id
    string    Project ID.
  san.[N]
    array<string>    Subject alternative names.
  serial_number
    string    Serial No.
  signature_algorithm
    string    Signature algorithm.
  state.[N]
    array<string>    State or province.
  type
    string    Certificate type. Options:
    
    - global: Global certificate.
    - instance: Gateway certificate.
  update_time
    string    Update time.
  version
    integer    Certificate version.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "issuer": [
    "mkcert development CA"
  ],
  "not_after": "2030-08-04T07:41:19Z",
  "not_before": "2019-06-01T00:00:00Z",
  "organization": [
    "mkcert development certificate"
  ],
  "organizational_unit": [
    "XXX\\\\DESKTOP-L2TFOFH"
  ],
  "san": [
    "www.company.com"
  ],
  "serial_number": "219450666855693268010130472645821723203",
  "signature_algorithm": "SHA256-RSA",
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

# UpdateCertificateV2

This API is used to modify an SSL certificate.

- Service: APIG (APIG)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/apigw/certificates/{{certificate_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --certificate_id
    required    string    path    Certificate ID.
  --cert_content
    required    string    body    Certificate content.
  --name
    required    string    body    Certificate name. It can contain 4 to 50 characters, starting with a letter. Only letters, digits, and underscores (_) are allowed.
  --private_key
    required    string    body    Certificate private key.
  --algorithm_type
    optional    string    body    Certificate algorithm type:
    - RSA
    - ECC
    - SM2
  --cert_content_sign
    optional    string    body    Signature certificate content. This parameter is mandatory only when algorithm_type is set to SM2.
  --instance_id
    optional    string    body    Gateway ID. This parameter is required if type is set to instance.
  --private_key_sign
    optional    string    body    Signature private key content. This parameter is mandatory only when algorithm_type is set to SM2.
  --trusted_root_ca
    optional    string    body    Trusted root certificate (CA).
  --type
    optional    string    body    Certificate type.
    - instance: Gateway certificate
    - global: Global certificate
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud APIG UpdateCertificateV2/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APIG UpdateCertificateV2/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "algorithm_type": "RSA",
    "cert_content": "-----BEGIN CERTIFICATE-----THIS IS YOUR CERT CONTENT-----END CERTIFICATE-----",
    "cert_content_sign": "string",
    "instance_id": "f0fa1789-3b76-433b-a787-9892951c620e",
    "name": "cert_demo",
    "private_key": "-----BEGIN RSA PRIVATE KEY-----THIS IS YOUR PRIVATE KEY-----END RSA PRIVATE KEY-----",
    "private_key_sign": "string",
    "trusted_root_ca": "-----BEGIN CERTIFICATE-----THIS IS YOUR CERT CONTENT-----END CERTIFICATE-----",
    "type": "instance"
  },
  "path": {
    "certificate_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud APIG UpdateCertificateV2/v2 --cli-profile=profileName --cli-jsonInput=request.json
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
  "error_code": "APIG.3325",
  "error_msg": "The dictionary name already exists"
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
  "error_code": "APIG.3093",
  "error_msg": "App quota c900c5612dbe451bb43cbcc49cfaf2f3 does not exist"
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

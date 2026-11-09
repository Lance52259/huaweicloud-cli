# ListCertificatesV2

This API is used to query the SSL certificates.

- Service: APIG (APIG)
- API Version: v2
- Request: `GET /v2/{{project_id}}/apigw/certificates`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    query    ID of the gateway to which the certificate belongs.
  --algorithm_type
    optional    string    query    Certificate algorithm type.
    - RSA
    - ECC
    - SM2
  --common_name
    optional    string    query    Certificate domain name.
  --limit
    optional    integer    query    Number of items displayed on each page. A value less than or equal to 0 will be automatically converted to 20, and a value greater than 500 will be automatically converted to 500.
  --name
    optional    string    query    Certificate name.
  --offset
    optional    integer    query    Offset from which the query starts. If the value is less than 0, it is automatically converted to 0.
  --signature_algorithm
    optional    string    query    Certificate signature algorithm.
  --type
    optional    string    query    Certificate type.
    - instance: Gateway certificate
    - global: Global certificate
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud APIG ListCertificatesV2/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APIG ListCertificatesV2/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "algorithm_type": "value",
    "common_name": "value",
    "instance_id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "signature_algorithm": "value",
    "type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud APIG ListCertificatesV2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  size
    integer    Length of the returned resource list.
  total
    integer    Number of resources that match the query conditions.
  certs.[N].algorithm_type
    string    Certificate algorithm type:
    - RSA
    - ECC
    - SM2
  certs.[N].common_name
    string    Domain name.
  certs.[N].create_time
    string    Creation time.
  certs.[N].id
    string    Certificate ID.
  certs.[N].instance_id
    string    Gateway ID.
    
    - If type is set to global, the default value is common.
    - If type is set to instance, a gateway ID is displayed.
  certs.[N].is_has_trusted_root_ca
    boolean    Whether a trusted root certificate (CA) exists. The value is true if trusted_root_ca exists in the bound certificate.
  certs.[N].name
    string    Certificate name.
  certs.[N].not_after
    string    Expiration time.
  certs.[N].project_id
    string    Project ID.
  certs.[N].san.[N]
    array<string>    SAN domain name.
  certs.[N].signature_algorithm
    string    Signature algorithm.
  certs.[N].type
    string    Certificate type.
    
    - global: Global certificate.
    - instance: Gateway certificate.
  certs.[N].update_time
    string    Update time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "certs": [
    {
      "algorithm_type": "RSA",
      "common_name": "apigtest.example.com",
      "create_time": "2021-08-26T07:27:06.304004Z",
      "id": "a27be832f2e9441c8127fe48e3b5ac67",
      "instance_id": "f0fa1789-3b76-433b-a787-9892951c620e",
      "name": "cert_demo",
      "not_after": "2021-04-26T09:03:30Z",
      "project_id": "73d69ae0cfcf460190522d06b60f05ad",
      "san": [
        "apigtest.example.com",
        "*.san.com"
      ],
      "signature_algorithm": "SHA256-RSA",
      "type": "instance",
      "update_time": "2021-08-26T07:27:06.304004Z"
    }
  ],
  "size": 1,
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "APIG.2012",
  "error_msg": "Invalid parameter value,parameterName:dict_name. Please refer to the support documentation"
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
### Error response example (HTTP 500)

```json
{
  "error_code": "APIG.9999",
  "error_msg": "System error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

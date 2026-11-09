# CreateCertificateByCsr

This API is used to issue a certificate with a CSR. The constraints are as follows: 
1. The default parameters are as follows: 
  - Default CA parameters: 
      - **keyUsage**: can be set to **digitalSignature**, **keyCertSign**, or **cRLSign**. The parameters in the CSR are preferentially used.
      - **SignatureHashAlgorithm**: SHA384
      - **PathLength**: 0 (customizable) 
  - Private certificate parameters: 
      - **keyUsage**: can be set to **digitalSignature keyAgreement**. The parameter in the CSR is preferentially used.
      - **SignatureHashAlgorithm**: SHA384
2. When **type** is set to **INTERMEDIATE_CA**, the created subordinate CA certificate has the following restrictions: 
  - It does not use the CA quota. The certificate is not returned when the CA list is queried. 
  - Only the following two APIs can be used to obtain the information:
       Obtaining certificate details: GET /v1/private-certificate-authorities/{ca_id} 
       Exporting a certificate: POST /v1/private-certificate-authorities/{ca_id}/export 
     **certificate_id** returned by this API indicates **ca_id** of the subordinate CA.
 - Cannot be used to issue a certificate. The key is kept by the user. 
3. If **type** is set to **ENTITY_CERT**, the created private certificate has the following features: 
  - It uses the private certificate quota. When the private certificate list is queried, the certificate is returned.
  - The usage of other private certificates is the same as that of other private certificates, except that the key information is not exported (the key information is kept by the user.). 
> Note: Use **\r\n** or **\n** to replace the newline characters to convert the CSR into a string. For details, see the example request. Note: The organization information, public key algorithm, and public key content of a certificate are included in the CSR file and cannot be obtained through APIs.

- Service: CCM (CCM)
- API Version: v1
- Request: `POST /v1/private-certificates/csr`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --csr
    required    string    body    Certificate signature request. Use **\r\n** or **\n** to replace the newline characters in the CSR. The replacement is not required if this API is requested through the console.
  --issuer_id
    required    string    body    ID of the parent CA.
  --validity.type
    required    string    body    Validity period type, which is mandatory. The options are as follows: 
      - **YEAR**: by the year (12 months)
      - **MONTH**:by the month (31 days)
      - **DAY**: by the day
      - **HOUR**: by the hour
  --validity.value
    required    integer    body    The certificate validity period. The value of this parameter varies depending on the value of **type**: 
      - Root CAs: The validity period is less than or equal to 30 years.
      - Subordinate CAs and private certificates: The validity period is less than or equal to 20 years.
  --enterprise_project_id
    optional    string    body    Enterprise project ID. If the enterprise project function is not enabled, you do not need to set this parameter.
    If the enterprise project function is enabled, you can set this parameter when querying a resource. If this parameter is not specified, the system searches for the required resource in all the enterprise projects that you have permissions for.
    In this case, the value of **enterprise_project_id** is **all**. The parameter value must meet one of the following requirements:
    - Is **all**
    - Is **0**
    - Matches the regular expression ^[0-9a-z]{8}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{12}$.
  --path_length
    optional    integer    body    Path length. This parameter is valid only when a subordinate CA is issued.
  --subject_alternative_names.[N].type
    optional    string    body    Type of the alternative name. Currently, only **DNS**, **IP**, **EMAIL**, and **URI** are allowed. 
    - **DNS**
    - **IP**
    - **EMAIL**
    - **URI**
  --subject_alternative_names.[N].value
    optional    string    body    Value of the corresponding alternative name type. 
      - **DNS**: Its value contains a maximum of 253 characters.
      - **IP**: Its value contains a maximum of 39 characters. IPv4 and IPv6 addresses are supported.
      - **EMAIL**: The value contains a maximum of 256 characters.
      - **URI**: The value contains a maximum of 253 characters.
  --type
    optional    string    body    Certificate type. This parameter is used to distinguish subordinate CA certificates from private certificates. 
      - **ENTITY_CERT**: indicates private certificates. The default value is used.
     - **INTERMEDIATE_CA**: indicates subordinate CAs.
  --validity.start_from
    optional    integer    body    Start time. The options are as follows: 
      - The format is a timestamp in milliseconds. For example, 1645146939688 indicates 2022-02-18 09:15:39.
      - The start time can begin no more than five minutes earlier than the current time. It means the value of **start_from** must be larger than the value of **current_time** minus 5 minutes.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CCM CreateCertificateByCsr --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CCM CreateCertificateByCsr --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "csr": "string",
    "enterprise_project_id": "string",
    "issuer_id": "string",
    "path_length": 0,
    "subject_alternative_names": [
      {
        "type": "string",
        "value": "string"
      }
    ],
    "type": "string",
    "validity": {
      "start_from": 0,
      "type": "string",
      "value": 0
    }
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CCM CreateCertificateByCsr --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  certificate_id
    string    ID of the certificate being issued.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "certificate_id": "e3e10fc6-5dff-4a70-9cb5-320d258a6215"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "PCA.XXX",
  "error_msg": "XXX"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "PCA.XXX",
  "error_msg": "XXX"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "PCA.XXX",
  "error_msg": "XXX"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "PCA.XXX",
  "error_msg": "XXX"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "PCA.XXX",
  "error_msg": "XXX"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

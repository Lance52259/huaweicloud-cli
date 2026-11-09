# CreateCertificate

This API is used to apply for a certificate.

- Service: CCM (CCM)
- API Version: v1
- Request: `POST /v1/private-certificates`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --distinguished_name.common_name
    required    string    body    Common certificate name (CN), the name can contain a maximum of 64 characters, including "-", "_", ".", "*", " ", ",", letters, digits, and Chinese characters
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
  --customized_extension.object_identifier
    optional    string    body    Object identifier 
    > The value of this parameter must be a dot-decimal notation string that complies with the ASN1 specifications, for example, 1.3.6.1.4.1.2011.4.99.
  --customized_extension.value
    optional    string    body    Custom attribute content.
  --distinguished_name.country
    optional    string    body    Country code, the value can contain only two characters. If you do not specify this parameter, the value corresponding to the parent CA is inherited by default.
  --distinguished_name.locality
    optional    string    body    Country/Region, the value can contain a maximum of 128 characters, including "-", "_", ".", "*", " ", ",", letters, digits, and Chinese characters.. If you do not specify this parameter, the value corresponding to the parent CA is inherited by default.
  --distinguished_name.organization
    optional    string    body    Organization name, the value can contain a maximum of 64 characters, including "-", "_", ".", "*", " ", ",", letters, digits, and Chinese characters.. If you do not specify this parameter, the value corresponding to the parent CA is inherited by default.
  --distinguished_name.organizational_unit
    optional    string    body    Organization Unit (OU), the value can contain a maximum of 64 characters, including "-", "_", ".", "*", " ", ",", letters, digits, and Chinese characters.. If you do not specify this parameter, the value corresponding to the parent CA is inherited by default.
  --distinguished_name.state
    optional    string    body    State or city name, the value can contain a maximum of 128 characters, including "-", "_", ".", "*", " ", ",", letters, digits, and Chinese characters.. If you do not specify this parameter, the value corresponding to the parent CA is inherited by default.
  --enterprise_project_id
    optional    string    body    Enterprise project ID. If the enterprise project function is not enabled, you do not need to set this parameter.
    If the enterprise project function is enabled, you can set this parameter when querying a resource. If this parameter is not specified, the system searches for the required resource in all the enterprise projects that you have permissions for.
    In this case, the value of **enterprise_project_id** is **all**. The parameter value must meet one of the following requirements:
    - Is **all**
    - Is **0**
    - Matches the regular expression ^[0-9a-z]{8}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{12}$.
  --extended_key_usage.client_auth
    optional    boolean    body    Client authentication. The OID is 1.3.6.1.5.5.7.3.2
    - **true**
    - **false**
    > Enable this enhanced key usage for the client certificate. The default value is false.
  --extended_key_usage.code_signing
    optional    boolean    body    Signing of downloadable executable code client authentication. The OID is 1.3.6.1.5.5.7.3.3.
    - **true**
    - **false**
    > The default value is false.
  --extended_key_usage.email_protection
    optional    boolean    body    Email protection. The OID is 1.3.6.1.5.5.7.3.4.
    - **true**
    - **false**
    > The default value is false.
  --extended_key_usage.server_auth
    optional    boolean    body    Server authentication. The OID is 1.3.6.1.5.5.7.3.1.
    - **true**
    - **false**
    > Enable this enhanced key usage for the server certificate. The default value is false.
  --extended_key_usage.smart_card_logon
    optional    boolean    body    Smart card login. The OID is 1.3.6.1.4.1.311.20.2.2.
    - **true**
    - **false**
    > Active Directory login. The default value is false.
  --extended_key_usage.time_stamping
    optional    boolean    body    Binding the hash of an object to a time. The OID is 1.3.6.1.5.5.7.3.8
    - **true**
    - **false**
    > The default value is false.
  --key_algorithm
    optional    string    body    Key algorithm. The options are as follows: 
      - **RSA2048**: RSA algorithm. The key length is 2048 bits.
      - **RSA4096**: RSA algorithm. The key length is 4096 bits.
      - **EC256**: Elliptic Curve Digital Signature Algorithm (ECDSA). The key length is 256 bits.
       - **EC384**: Elliptic Curve Digital Signature Algorithm (ECDSA). The key length is 384 bits.
      - **SM2**: Elliptic curve algorithm (signature hash algorithm SM3) issued by the China State Cryptography Administration. The key length is 256 bits. (Huawei Cloud Chinese Mainland website)
  --key_usages.[N]
    optional    array<string>    body    Key usage. For details, see [4.2.1.3] in RFC 5280 (https://datatracker.ietf.org/doc/html/rfc5280#section-4.2.1.3) 
      - **digitalSignature**: used as digital signatures.
      - **nonRepudiation**: used for non-repudiation
      - **keyEncipherment**: used to encrypt key data.
      - **dataEncipherment**: used to encrypt data.
      - **keyAgreement**: used for key negotiation
      - **keyCertSign**: used to issue a certificate.
      - **cRLSign**: used to issue the revocation list.
      - **encipherOnly**: used only for encryption.
      - **decipherOnly**: used only for decryption.
  --signature_algorithm
    optional    string    body    Signature hash algorithm. The options are as follows: 
      - **SHA256**
      - **SHA384**
      - **SHA512**
      - **SM3** (Huawei Cloud Chinese Mainland website)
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
  --validity.start_from
    optional    integer    body    Start time. The options are as follows: 
      - The format is a timestamp in milliseconds. For example, 1645146939688 indicates 2022-02-18 09:15:39.
      - The start time can begin no more than five minutes earlier than the current time. It means the value of **start_from** must be larger than the value of **current_time** minus 5 minutes.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CCM CreateCertificate --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CCM CreateCertificate --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "customized_extension": {
      "object_identifier": "string",
      "value": "string"
    },
    "distinguished_name": {
      "common_name": "string",
      "country": "string",
      "locality": "string",
      "organization": "string",
      "organizational_unit": "string",
      "state": "string"
    },
    "enterprise_project_id": "string",
    "extended_key_usage": {
      "client_auth": true,
      "code_signing": true,
      "email_protection": true,
      "server_auth": true,
      "smart_card_logon": true,
      "time_stamping": true
    },
    "issuer_id": "string",
    "key_algorithm": "string",
    "key_usages": [
      {}
    ],
    "signature_algorithm": "string",
    "subject_alternative_names": [
      {
        "type": "string",
        "value": "string"
      }
    ],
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
hcloud CCM CreateCertificate --cli-profile=profileName --cli-jsonInput=request.json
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
  "certificate_id": "ae9a326a-b61e-4446-854d-cda30ffe31f5"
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

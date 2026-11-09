# IssueCertificateAuthorityCertificate

This API is used to activate a CA.
> You can activate a certificate only when it is in the **Pending activation** status.

- Service: CCM (CCM)
- API Version: v1
- Request: `POST /v1/private-certificate-authorities/{{ca_id}}/activate`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --ca_id
    required    string    path    ID of the subordinate CA you want to activate.
  --issuer_id
    required    string    body    ID of the parent CA.
  --signature_algorithm
    required    string    body    Signature hash algorithm. The options are as follows: 
      - **SHA256**
      - **SHA384**
      - **SHA512**
      - **SM3** (Huawei Cloud Chinese Mainland website)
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
  --crl_configuration.crl_name
    optional    string    body    Name of the certificate revocation list. 
    > If you do not specify this parameter, the system uses the ID of the parent CA that issues the current certificate by default.
  --crl_configuration.enabled
    optional    boolean    body    Whether to enable the gray release function of CRL. 
    - **true**
    - **false**
  --crl_configuration.obs_bucket_name
    optional    string    body    Specifies the OBS bucket name. 
    > To enable the CRL release function: 
    > - This parameter is mandatory. You must have created an agency and assigned PCA permissions on OBS to it. For details, see ** Certificate Revocation > Checking Permissions of an Agency ** and ** Certificate Revocation > Creating an Agency **.
    > - The specified OBS bucket must exist. Otherwise, an error will be reported.
  --crl_configuration.valid_days
    optional    integer    body    CRL update interval, in days. This parameter is mandatory when the CRL release function is enabled.
  --distinguished_name.common_name
    optional    string    body    Common certificate name (CN), the name can contain a maximum of 64 characters, including "-", "_", ".", "*", " ", ",", letters, digits, and Chinese characters.
  --distinguished_name.country
    optional    string    body    Country code, the value can contain only two characters.
  --distinguished_name.locality
    optional    string    body    Country/Region, the value can contain a maximum of 128 characters, including "-", "_", ".", "*", " ", ",", letters, digits, and Chinese characters.
  --distinguished_name.organization
    optional    string    body    Organization name, the value can contain a maximum of 64 characters, including "-", "_", ".", "*", " ", ",", letters, digits, and Chinese characters.
  --distinguished_name.organizational_unit
    optional    string    body    Organization Unit (OU), the value can contain a maximum of 64 characters, including "-", "_", ".", "*", " ", ",", letters, digits, and Chinese characters.
  --distinguished_name.state
    optional    string    body    State or city name, the value can contain a maximum of 128 characters, including "-", "_", ".", "*", " ", ",", letters, digits, and Chinese characters.
  --enterprise_project_id
    optional    string    body    Enterprise project ID. If the enterprise project function is not enabled, you do not need to set this parameter.
    If the enterprise project function is enabled, you can set this parameter when querying a resource. If this parameter is not specified, the system searches for the required resource in all the enterprise projects that you have permissions for.
    In this case, the value of **enterprise_project_id** is **all**. The parameter value must meet one of the following requirements:
    - Is **all**
    - Is **0**
    - Matches the regular expression ^[0-9a-z]{8}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{12}$.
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
     - The default values are as follows: 
    > - Root CA certificate: The default value is **[digitalSignature,keyCertSign,cRLSign]**. The value you specified will be ignored.
    > - Subordinate CA certificate: The default value is **[digitalSignature,keyCertSign,cRLSign]**. You can customize the value.
  --path_length
    optional    integer    body    Path length.
  --type
    optional    string    body    Type of the CA you want to create: (This parameter is mandatory if Yearly/Monthly CA is activated.)
    - **ROOT** : root CA
    - **SUBORDINATE** : subordinate CA
  --validity.start_from
    optional    integer    body    Start time. The options are as follows: 
      - The format is a timestamp in milliseconds. For example, 1645146939688 indicates 2022-02-18 09:15:39.
      - The start time can begin no more than five minutes earlier than the current time. It means the value of **start_from** must be larger than the value of **current_time** minus 5 minutes.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CCM IssueCertificateAuthorityCertificate --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CCM IssueCertificateAuthorityCertificate --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "crl_configuration": {
      "crl_name": "string",
      "enabled": true,
      "obs_bucket_name": "string",
      "valid_days": 0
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
    "issuer_id": "string",
    "key_algorithm": "string",
    "key_usages": [
      {}
    ],
    "path_length": 0,
    "signature_algorithm": "string",
    "type": "string",
    "validity": {
      "start_from": 0,
      "type": "string",
      "value": 0
    }
  },
  "path": {
    "ca_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CCM IssueCertificateAuthorityCertificate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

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

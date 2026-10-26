# ListCertificateAuthority

This API is used to query the CA list.

- Service: CCM (CCM)
- API Version: v1
- Request: `GET /v1/private-certificate-authorities`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --limit
    optional    integer    query    The number of returned records. The default value is **10**.
  --name
    optional    string    query    The CA certificate name (**CN**) filter. This parameter is used to obtain the set of CA certificates whose names contain a specific value.
  --offset
    optional    integer    query    Index position. The query starts from the next record indexed by this parameter. The default value is **0**.
  --sort_dir
    optional    string    query    Sorting sequence. The options are as follows: 
    - **DESC**: descending order (default)
    - **ASC**: ascending order
  --sort_key
    optional    string    query    Sorting attribute. The following attributes are available now: 
    - **create_time**: certificate creation time (default)
    - **common_name**: certificate name
    - **type**: CA certificate type
    - **not_after**: certificate expiration time
  --status
    optional    string    query    The CA certificate status. You can search CA certificates by status. 
    - **PENDING**: The CA certificate is not activated. The CA cannot issue certificates.
    - **ACTIVED**: The CA certificate has been activated. You can use the CA to issue certificates.
    - **DISABLED**: The CA certificate is disabled. The CA cannot issue certificates.
    - **DELETED**: The CA certificate is to be deleted as scheduled. In this state, the CA cannot issue certificates.
    - **EXPIRED**: The CA certificate has expired. An expired CA cannot issue certificates.
  --type
    optional    string    query    CA certificate types: 
    - **ROOT**: root CA certificate
    - **SUBORDINATE**: subordinate CA certificate
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CCM ListCertificateAuthority --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CCM ListCertificateAuthority --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "limit": 1,
    "name": "value",
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value",
    "status": "value",
    "type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CCM ListCertificateAuthority --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number of CA certificates
  certificate_authorities.[N].ca_id
    string    ID of the CA certificate
  certificate_authorities.[N].type
    string    The CA type can be: 
      - **ROOT**: root CA
     - **SUBORDINATE**: subordinate CA
  certificate_authorities.[N].status
    string    CA certificate status: 
      - **PENDING**: The CA certificate is not activated. The CA cannot issue certificates.
     - **ACTIVED**: The CA certificate has been activated. You can use the CA to issue certificates.
     - **DISABLED**: The CA certificate is disabled. The CA cannot issue certificates.
     - **DELETED**: The CA certificate is to be deleted as scheduled. In this state, the CA cannot issue certificates.
     - **EXPIRED**: The CA certificate has expired. An expired CA cannot issue certificates.
  certificate_authorities.[N].path_length
    integer    CA path length. 
    > Note: The path length of the generated root CA certificate is not limited, but this field is set to **7** in the database. The path length of a subordinate CA is specified by you when you create subordinate CA. The default value is **0**.
  certificate_authorities.[N].issuer_id
    string    The ID of the CA certificate that issues the certificate. For a root CA, the value of this parameter is **null**.
  certificate_authorities.[N].issuer_name
    string    The name of the parent CA certificate. For a root CA, the value of this parameter is **null**.
  certificate_authorities.[N].key_algorithm
    string    Key algorithm
  certificate_authorities.[N].signature_algorithm
    string    Signature hash algorithm.
  certificate_authorities.[N].freeze_flag
    integer    Freezing tag: 
      - **0**: non-frozen
     - Other values: frozen state. This is currently reserved.
  certificate_authorities.[N].gen_mode
    string    Certificate generation method. 
     - **GENERATE**: generated by the PCA system.
     - **IMPORT**: imported externally.
     - **CSR**: issued by an internal CA with CSRs imported externally. This means the private key is not managed by PCA.
  certificate_authorities.[N].serial_number
    string    Serial number of the certificate.
  certificate_authorities.[N].create_time
    integer    Time the certificate was created. The value is a timestamp in milliseconds.
  certificate_authorities.[N].delete_time
    integer    Time the certificate was deleted. The value is a timestamp in milliseconds.
  certificate_authorities.[N].not_before
    integer    Time the certificate was created. The value is a timestamp in milliseconds.
  certificate_authorities.[N].not_after
    integer    Time the certificate expires. The value is a timestamp in milliseconds.
  certificate_authorities.[N].distinguished_name.common_name
    string    Common certificate name (CN), the name can contain a maximum of 64 characters, including "-", "_", ".", "*", " ", ",", letters, digits, and Chinese characters.
  certificate_authorities.[N].distinguished_name.country
    string    Country code, the value can contain only two characters.
  certificate_authorities.[N].distinguished_name.state
    string    State or city name, the value can contain a maximum of 128 characters, including "-", "_", ".", "*", " ", ",", letters, digits, and Chinese characters.
  certificate_authorities.[N].distinguished_name.locality
    string    Country/Region, the value can contain a maximum of 128 characters, including "-", "_", ".", "*", " ", ",", letters, digits, and Chinese characters.
  certificate_authorities.[N].distinguished_name.organization
    string    Organization name, the value can contain a maximum of 64 characters, including "-", "_", ".", "*", " ", ",", letters, digits, and Chinese characters.
  certificate_authorities.[N].distinguished_name.organizational_unit
    string    Organization Unit (OU), the value can contain a maximum of 64 characters, including "-", "_", ".", "*", " ", ",", letters, digits, and Chinese characters.
  certificate_authorities.[N].crl_configuration.enabled
    boolean    Whether to enable the gray release function of CRL. 
    - **true**
    - **false**
  certificate_authorities.[N].crl_configuration.crl_name
    string    Name of the certificate revocation list. 
    > If you do not specify this parameter, the system uses the ID of the parent CA that issues the current certificate by default.
  certificate_authorities.[N].crl_configuration.obs_bucket_name
    string    OBS bucket name.
  certificate_authorities.[N].crl_configuration.valid_days
    integer    CRL update interval, in days. This parameter is mandatory when the CRL release function is enabled.
  certificate_authorities.[N].crl_configuration.crl_dis_point
    string    The address of the CRL file in the OBS bucket. 
    > This parameter is composed of **crl_name**, ** obs_bucket_name**, and OBS address.
  certificate_authorities.[N].enterprise_project_id
    string    -| Enterprise project ID. - If the enterprise project function is not enabled, you do not need to set this parameter. - If the enterprise project function is enabled, you can set this parameter when creating a resource. If this parameter is not specified, the resource you create will be put under the default enterprise project (whose project ID is **0**). If you do not have the permission to create resources under the default enterprise project, an error will be reported.
  certificate_authorities.[N].free_quota
    integer    Free Certificate Quota。
  certificate_authorities.[N].charging_mode
    integer    charge mode:
      - **0** : Yearly/Monthly.
      - **1** : Pay-per-use.
  certificate_authorities.[N].cluster_id
    string    dhsm cluster id.
  certificate_authorities.[N].domain_id
    string    Account ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "certificate_authorities": [
    {
      "ca_id": "a6bbf0be-79f3-4f66-858a-0fdcb96dfcbe",
      "create_time": 1646623375000,
      "crl_configuration": {
        "crl_dis_point": null,
        "crl_name": null,
        "enabled": false,
        "obs_bucket_name": null,
        "valid_days": null
      },
      "delete_time": null,
      "distinguished_name": {
        "common_name": "CSR_123",
        "country": "cn",
        "locality": "shanghai",
        "organization": "shanghai",
        "organizational_unit": "shanghai",
        "state": "shanghai"
      },
      "freeze_flag": 0,
      "gen_mode": "GENERATE",
      "issuer_id": null,
      "issuer_name": null,
      "key_algorithm": "EC384",
      "not_after": 1678159435000,
      "not_before": 1646623375000,
      "path_length": 7,
      "serial_number": "202203070322544291829058",
      "signature_algorithm": "SHA384",
      "status": "ACTIVED",
      "type": "ROOT"
    },
    {
      "ca_id": "fb7bd6a6-6a11-4a58-8710-a3c0a620aedc",
      "create_time": 1632797953000,
      "crl_configuration": {
        "crl_dis_point": null,
        "crl_name": null,
        "enabled": false,
        "obs_bucket_name": null,
        "valid_days": null
      },
      "delete_time": null,
      "distinguished_name": {
        "common_name": "pca-ca",
        "country": "CN",
        "locality": "Chengdu",
        "organization": "Huawei",
        "organizational_unit": "CloudBU",
        "state": "Sichuan"
      },
      "freeze_flag": 0,
      "gen_mode": "GENERATE",
      "issuer_id": null,
      "issuer_name": null,
      "key_algorithm": "RSA2048",
      "not_after": 1727492412000,
      "not_before": 1632797952000,
      "path_length": 7,
      "serial_number": "202109280259122080649087",
      "signature_algorithm": "SHA256",
      "status": "ACTIVED",
      "type": "ROOT"
    }
  ],
  "total": 2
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

# ShowCertificatesHttpsInfo

Querying All Domain Names Associated with HTTPS Certificates

- Service: CDN (CDN)
- API Version: v2
- Request: `GET /v1.0/cdn/domains/https-certificate-info`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_name
    optional    string    query    Specifies the accelerated domain name.
  --enterprise_project_id
    optional    string    query    Enterprise project that the resource belongs to. This parameter is valid only when the enterprise project function is enabled. The value **all** indicates all projects. This parameter is mandatory when you use an IAM user to call this API.
    
    Obtain the enterprise project ID by calling the ListEnterpriseProject API of Enterprise Project Management Service (EPS).
  --page_number
    optional    integer    query    Specifies the page number. The value ranges from 1 to 65,535. If this parameter is not set, the default value **1** is used.
  --page_size
    optional    integer    query    Specifies the number of records on each page. The value ranges from 1 to 10,000. If this parameter is not set, the default value **30** is used.
  --user_domain_id
    optional    string    query    Specifies the domain ID of the domain name's owner.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CDN ShowCertificatesHttpsInfo/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CDN ShowCertificatesHttpsInfo/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "domain_name": "value",
    "enterprise_project_id": "value",
    "page_number": 1,
    "page_size": 1,
    "user_domain_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CDN ShowCertificatesHttpsInfo/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Specifies the total number of queried records.
  https.[N].domain_id
    string    **Definition**
    Domain name ID.
    **Constraints**
    N/A
    **Range**
    N/A
  https.[N].domain_name
    string    **Definition**
    Domain name associated with the certificate.
    **Constraints**
    N/A
    **Range**
    N/A
  https.[N].cert_name
    string    **Definition**
    Certificate name.
    **Constraints**
    N/A
    **Range**
    N/A
  https.[N].certificate
    string    **Definition**
    Certificate content.
    **Constraints**
    N/A
    **Range**
    N/A
  https.[N].private_key
    string    **Definition**
    Private key.
    **Constraints**
    N/A
    **Range**
    N/A
  https.[N].certificate_type
    integer    Certificate type. Possible values: 0 (your own certificate), 1 (Huawei-managed certificate), and 2 (SCM certificate).
  https.[N].expiration_time
    integer    **Definition**
    Certificate expiration time. The value is a Unix timestamp, in milliseconds.
    **Constraints**
    N/A
    **Range**
    N/A
  https.[N].https_status
    integer    Whether HTTPS is enabled. **0**: HTTPS is disabled. **1**: HTTPS is enabled and the origin protocol is the same as that of user requests. **2**: HTTPS is enabled and the origin protocol is HTTP.
  https.[N].force_redirect_https
    integer    Whether force redirect to HTTPS is enabled. Possible values: **0** (no) and **1** (yes).
  https.[N].force_redirect_config.switch
    integer    Specifies whether to enable forcible redirect. Possible values: **1** (enabled) and **0** (disabled).
  https.[N].force_redirect_config.redirect_type
    string    Specifies the protocol to which requests are forcibly redirected. Possible values: **http** and **https**.
  https.[N].http2
    integer    Specifies whether to use HTTP/2. Possible values: **1** (yes) and **0** (no).
  https.[N].certificates.[N].certificate_type
    string    **Definition**
    Certificate category.
    **Constraints**
    N/A
    **Range**
    - **server**: international certificate
    - **server_sm**: Chinese (SM) certificate
    
    **Default Value**
    N/A
  https.[N].certificates.[N].certificate_source
    integer    **Definition**
    Certificate source.
    **Constraints**
    N/A
    **Range**
    - **0**: self-managed certificate
    - **1**: cloud-managed certificate
    - **2**: SCM certificate
    
    **Default Value**
    N/A
  https.[N].certificates.[N].certificate_name
    string    **Definition**
    Certificate name.
    **Constraints**
    N/A
    **Range**
    N/A
  https.[N].certificates.[N].certificate_value
    string    **Definition**
    Certificate content.
    **Constraints**
    N/A
    **Range**
    N/A
  https.[N].certificates.[N].private_key
    string    **Definition**
    Private key.
    **Constraints**
    N/A
    **Range**
    N/A
  https.[N].certificates.[N].enc_certificate_value
    string    **Definition**
    Content of the Chinese (SM) encryption certificate.
    **Constraints**
    N/A
    **Range**
    N/A
  https.[N].certificates.[N].enc_private_key
    string    **Definition**
    Private key of the Chinese (SM) encryption certificate.
    **Constraints**
    N/A
    **Range**
    N/A
  https.[N].certificates.[N].expire_time
    integer    **Definition**
    Certificate expiration time. The value is a Unix timestamp, in milliseconds.
    **Constraints**
    N/A
    **Range**
    N/A
  https.[N].certificates.[N].scm_certificate_id
    string    **Definition**
    SCM certificate ID.
    **Constraints**
    N/A
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "https": [
    {
      "cert_name": "cdn_test",
      "certificate": "-----BEGIN CERTIFICATE-----XX-----END CERTIFICATE-----",
      "certificate_type": 0,
      "domain_id": "3e****************************63",
      "domain_name": "www.example.com",
      "expiration_time": 1606187416000,
      "force_redirect_config": {
        "redirect_type": "http",
        "switch": 1
      },
      "force_redirect_https": 2,
      "http2": 0,
      "https_status": 1,
      "private_key": null
    }
  ],
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# UpdateDomainMultiCertificates

If you associate a certificate with multiple domain names, you need to enable force HTTP settings for the domain names.

- Service: CDN (CDN)
- API Version: v2
- Request: `PUT /v1.0/cdn/domains/config-https-info`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --enterprise_project_id
    optional    string    query    Enterprise project that the domain name to be modified belongs to. This parameter is valid only when the enterprise project function is enabled. The value **all** indicates all projects. This parameter is mandatory when you use an IAM user to call this API.
    
    Obtain the enterprise project ID by calling the ListEnterpriseProject API of Enterprise Project Management Service (EPS).
  --https.access_origin_way
    optional    integer    body    **Definition**
    Origin protocol.
    **Constraints**
    N/A
    **Range**
    - **1**: same as user
    - **2**: HTTP
    - **3**: HTTPS
    
    **Default Value**
    2
  --https.cert_name
    optional    string    body    **Definition**
    Certificate name.
    **Constraints**
    This parameter is mandatory when **https_switch** is set to **1**.
    **Range**
    The value can contain 3 to 64 characters. Only letters, digits, hyphens (-), underscores (_), and spaces are allowed.
    **Default Value**
    N/A
  --https.certificate
    optional    string    body    **Definition**
    SSL certificate content.
    **Constraints**
    - Only the PEM format is supported.
    - This parameter is optional if a certificate is not required.
    - This parameter is mandatory when a certificate is configured for the first time.
    - A complete certificate chain is required.
    
    **Range**
    The certificate chain cannot exceed 20 KB.
    **Default Value**
    N/A
  --https.certificate_type
    optional    integer    body    **Definition**
    Certificate type.
    **Constraints**
    N/A
    **Range**
    - **0**: self-managed certificate
    - **2**: SCM certificate
    
    **Default Value**
    0
  --https.certificates.[N].cert_name
    optional    string    body    **Definition**
    Certificate name.
    **Constraints**
    N/A
    **Range**
    - The value can contain 3 to 64 characters.
    - Letters, digits, hyphens (-), underscores (_), and spaces are allowed.
    
    **Default Value**
    N/A
  --https.certificates.[N].certificate
    optional    string    body    **Definition**
    SSL certificate content.
    **Constraints**
    - Only the PEM format is supported.
    - A complete certificate chain is required.
    
    **Range**
    The certificate chain cannot exceed 20 KB.
    **Default Value**
    N/A
  --https.certificates.[N].certificate_category
    optional    integer    body    **Definition**
    Certificate category.
    **Constraints**
    N/A
    **Range**
    - **0**: international certificate
    - **1**: Chinese (SM) certificate
    
    **Default Value**
    N/A
  --https.certificates.[N].certificate_type
    optional    integer    body    **Definition**
    Certificate type.
    **Constraints**
    N/A
    **Range**
    - **0**: self-managed certificate
    - **1**: cloud-managed certificate
    - **2**: SCM certificate
    
    **Default Value**
    N/A
  --https.certificates.[N].enc_certificate
    optional    string    body    **Definition**
    Content of the Chinese (SM) encryption certificate.
    **Constraints**
    This parameter is mandatory when **certificate_category** is set to **1** and **certificate_type** is set to **0**. It must be specified together with **enc_private_key**.
    **Range**
    N/A
    **Default Value**
    N/A
  --https.certificates.[N].enc_private_key
    optional    string    body    **Definition**
    Private key of the Chinese (SM) encryption certificate.
    **Constraints**
    This parameter is mandatory when **certificate_category** is set to **1** and **certificate_type** is set to **0**. It must be specified together with **enc_certificate**.
    **Range**
    N/A
    **Default Value**
    N/A
  --https.certificates.[N].private_key
    optional    string    body    **Definition**
    Private key of the SSL certificate.
    **Constraints**
    - Only the PEM format is supported.
    
    **Range**
    N/A
    **Default Value**
    N/A
  --https.certificates.[N].scm_certificate_id
    optional    string    body    **Definition**
    SCM certificate ID. This parameter is mandatory when an SCM certificate is configured.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --https.domain_name
    optional    string    body    **Definition**
    Domain names for which the HTTPS certificate needs to be configured.
    **Constraints**
    - Separate domain names with commas (,).
    - Add up to 50 domain names.
    
    **Range**
    N/A
    **Default Value**
    N/A
  --https.force_redirect_config.redirect_type
    optional    string    body    Specifies the protocol to which requests are forcibly redirected. Possible values: **http** and **https**.
  --https.force_redirect_config.switch
    optional    integer    body    Specifies whether to enable forcible redirect. Possible values: **1** (enabled) and **0** (disabled).
  --https.force_redirect_https
    optional    integer    body    **Definition**
    Whether to enable force redirect to HTTPS to force clients to use HTTPS to access CDN PoPs.
    > This parameter will be deprecated soon. You are advised to use **force_redirect_config**.
    
    **Constraints**
    N/A
    **Range**
    - **0**: disabled
    - **1**: enabled
    
    **Default Value**
    0
  --https.http2
    optional    integer    body    **Definition**
    Whether to enable HTTP/2 to allow clients to use HTTP/2 when accessing CDN PoPs.
    **Constraints**
    N/A
    **Range**
    - **0**: disabled
    - **1**: enabled
    
    **Default Value**
    0
  --https.https_switch
    optional    integer    body    **Definition**
    Certificate status.
    **Constraints**
    When **https_switch** is set to **1**, the certificate must be specified.
    **Range**
    - **0**: disabled
    - **1**: enabled
    
    **Default Value**
    N/A
  --https.private_key
    optional    string    body    **Definition**
    Private key of the SSL certificate.
    **Constraints**
    - Only the PEM format is supported.
    - This parameter is optional if a certificate is not required.
    - This parameter is mandatory when a certificate is configured for the first time.
    
    **Range**
    N/A
    **Default Value**
    N/A
  --https.scm_certificate_id
    optional    string    body    **Definition**
    SCM certificate ID, which can be obtained using the CCM API for listing certificates.
    **Constraints**
    This parameter is mandatory when an SCM certificate is configured.
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CDN UpdateDomainMultiCertificates/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CDN UpdateDomainMultiCertificates/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "https": {
      "access_origin_way": 0,
      "cert_name": "string",
      "certificate": "string",
      "certificate_type": 0,
      "certificates": [
        {
          "cert_name": "string",
          "certificate": "string",
          "certificate_category": 0,
          "certificate_type": 0,
          "enc_certificate": "string",
          "enc_private_key": "string",
          "private_key": "string",
          "scm_certificate_id": "string"
        }
      ],
      "domain_name": "string",
      "force_redirect_config": {
        "redirect_type": "string",
        "switch": 0
      },
      "force_redirect_https": 0,
      "http2": 0,
      "https_switch": 0,
      "private_key": "string",
      "scm_certificate_id": "string"
    }
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CDN UpdateDomainMultiCertificates/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  https.domain_name
    string    **Definition**
    Domain name list.
    **Constraints**
    N/A
    **Range**
    N/A
  https.https_switch
    integer    Specifies whether to enable HTTPS. Possible values: **0** (disabled) and **1** (enabled). If you set this parameter to **1**, a certificate must be configured.
  https.access_origin_way
    integer    Specifies the origin protocol. Possible values: **1** (same as user requests), **2** (HTTP, default value), and **3** (HTTPS).
  https.force_redirect_https
    integer    Specifies whether to forcibly redirect requests to HTTPS. Possible values: **0** (no) and **1** (yes). You are advised to use **force_redirect_config** to configure the settings.
  https.force_redirect_config.switch
    integer    Specifies whether to enable forcible redirect. Possible values: **1** (enabled) and **0** (disabled).
  https.force_redirect_config.redirect_type
    string    Specifies the protocol to which requests are forcibly redirected. Possible values: **http** and **https**.
  https.http2
    integer    Specifies whether to use HTTP/2. Possible values: **0** (no) and **1** (yes).
  https.cert_name
    string    **Definition**
    Certificate name.
    **Constraints**
    N/A
    **Range**
    N/A
  https.certificate
    string    **Definition**
    Certificate content.
    **Constraints**
    N/A
    **Range**
    N/A
  https.certificate_type
    integer    Certificate type. Possible values:
    - **0**: self-owned certificate
    - **2**: SCM certificate
  https.expiration_time
    integer    Specifies the time when the certificate expires.
  https.certificate_category
    integer    **Definition**
    Certificate category.
    **Constraints**
    N/A
    **Range**
    - **0**: international certificate
    - **1**: Chinese (SM) certificate
    
    **Default Value**
    N/A
  https.certificates.[N].cert_name
    string    **Definition**
    Certificate name.
    **Constraints**
    N/A
    **Range**
    - The value can contain 3 to 64 characters.
    - Letters, digits, hyphens (-), underscores (_), and spaces are allowed.
    
    **Default Value**
    N/A
  https.certificates.[N].certificate_category
    integer    **Definition**
    Certificate category.
    **Constraints**
    N/A
    **Range**
    - **0**: international certificate
    - **1**: Chinese (SM) certificate
    
    **Default Value**
    N/A
  https.certificates.[N].certificate_type
    integer    **Definition**
    Certificate type.
    **Constraints**
    N/A
    **Range**
    - **0**: self-managed certificate
    - **1**: cloud-managed certificate
    - **2**: SCM certificate
    
    **Default Value**
    N/A
  https.certificates.[N].certificate
    string    **Definition**
    SSL certificate content.
    **Constraints**
    - Only the PEM format is supported.
    - A complete certificate chain is required.
    
    **Range**
    The certificate chain cannot exceed 20 KB.
    **Default Value**
    N/A
  https.certificates.[N].private_key
    string    **Definition**
    Private key of the SSL certificate.
    **Constraints**
    - Only the PEM format is supported.
    
    **Range**
    N/A
    **Default Value**
    N/A
  https.certificates.[N].enc_certificate
    string    **Definition**
    Content of the Chinese (SM) encryption certificate.
    **Constraints**
    This parameter is mandatory when **certificate_category** is set to **1** and **certificate_type** is set to **0**. It must be specified together with **enc_private_key**.
    **Range**
    N/A
    **Default Value**
    N/A
  https.certificates.[N].enc_private_key
    string    **Definition**
    Private key of the Chinese (SM) encryption certificate.
    **Constraints**
    This parameter is mandatory when **certificate_category** is set to **1** and **certificate_type** is set to **0**. It must be specified together with **enc_certificate**.
    **Range**
    N/A
    **Default Value**
    N/A
  https.certificates.[N].scm_certificate_id
    string    **Definition**
    SCM certificate ID. This parameter is mandatory when an SCM certificate is configured.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  status
    string    Execution result. The value can be **success** or **fail**.
  result.[N].domain_name
    string    Domain name.
  result.[N].status
    string    Execution result. The value can be **success** or **fail**.
  result.[N].reason
    string    Failure cause.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "https": {
    "access_origin_way": 2,
    "cert_name": "cdn_test_cert",
    "certificate": "-----BEGIN CERTIFICATE----------END CERTIFICATE-----",
    "certificate_type": 0,
    "domain_name": "example1.com",
    "expiration_time": 1925791912000,
    "force_redirect_config": {
      "redirect_type": "https",
      "switch": 1
    },
    "force_redirect_https": 1,
    "http2": 0,
    "https_switch": 1
  },
  "result": [
    {
      "domain_name": "example1.com",
      "status": "success"
    }
  ],
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

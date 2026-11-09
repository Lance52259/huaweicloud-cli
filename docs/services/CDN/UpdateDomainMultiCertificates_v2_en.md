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
    optional    integer    body    Origin protocol. Possible values: **1** (same as user requests), **2** (HTTP, default value), and **3** (HTTPS, only on Huawei nodes).
  --https.cert_name
    optional    string    body    Certificate name. This parameter is mandatory when a certificate is configured. The value contains 3 to 64 characters.
  --https.certificate
    optional    string    body    SSL certificate content used by HTTPS. Only the PEM format is supported. This parameter is mandatory only when a certificate is configured for the first time.
  --https.certificate_type
    optional    integer    body    Specifies the certificate type. Possible values: **0** (your own certificate) and **2** (SCM certificate). If you do not set this parameter, the value **0** is used by default.
  --https.domain_name
    optional    string    body    Specifies the domain name list. Domain names are separated by commas (,). Up to 50 domain names are supported.
  --https.force_redirect_config.redirect_type
    optional    string    body    Specifies the protocol to which requests are forcibly redirected. Possible values: **http** and **https**.
  --https.force_redirect_config.switch
    optional    integer    body    Specifies whether to enable forcible redirect. Possible values: **1** (enabled) and **0** (disabled).
  --https.force_redirect_https
    optional    integer    body    Whether force HTTPS is enabled. Possible values: **0** (no) and **1** (yes). If this parameter is empty, force HTTPS is disabled. (This parameter is about to go offline. You are advised to use **force_redirect_config**.)
  --https.http2
    optional    integer    body    Specifies whether to use HTTP/2. Possible values: **0** (no) and **1** (yes). If this parameter is empty, HTTP/2 is not used by default.
  --https.https_switch
    optional    integer    body    Whether HTTPS is enabled. Possible values: **0** (disabled) and **1** (enabled). If you set this parameter to **1**, a certificate must be configured.
  --https.private_key
    optional    string    body    SSL certificate key used by HTTPS. Only the PEM format is supported. This parameter is mandatory only when a certificate is configured for the first time.
  --https.scm_certificate_id
    optional    string    body    SCM certificate ID.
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
    string    Specifies the domain name list.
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
    string    Specifies the certificate name. The value contains 3 to 32 characters.
  https.certificate
    string    Specifies the certificate body.
  https.certificate_type
    integer    Certificate type. Possible values:
    - **0**: self-owned certificate
    - **2**: SCM certificate
  https.expiration_time
    integer    Specifies the time when the certificate expires.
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

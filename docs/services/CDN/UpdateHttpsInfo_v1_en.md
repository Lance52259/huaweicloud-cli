# UpdateHttpsInfo

This API is used to configure HTTPS settings for an accelerated domain name. You can deploy the HTTPS settings on all CDN nodes to implement secure acceleration.

- Service: CDN (CDN)
- API Version: v1
- Request: `PUT /v1.0/cdn/domains/{{domain_id}}/https-info`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Domain name ID.
  --enterprise_project_id
    optional    string    query    Enterprise project that the domain name to be modified belongs to. This parameter is valid only when the enterprise project function is enabled. The value **all** indicates all projects. This parameter is mandatory when you use an IAM user to call this API.
    
    Obtain the enterprise project ID by calling the ListEnterpriseProject API of Enterprise Project Management Service (EPS).
  --https.cert_name
    required    string    body    Specifies the certificate name. The value contains 3 to 32 characters.
  --https.https_status
    required    integer    body    Specifies whether to enable HTTPS. Possible values: **0**: Disable HTTPS. The certificate and private key are not required. **1**: Enable HTTPS and select **Same as user** for **Origin Protocol**. **2**: Enable HTTPS and select **HTTP** for **Origin Protocol**. **3**: Enable HTTPS and select **HTTPS** for **Origin Protocol**. The certificate and private key are required when you configure the certificate for the first time. You will need to specify the certificate and private key when you enable HTTPS, except that you have already configured the certificate and private key before.
  --https.certificate
    optional    string    body    Specifies the body of the certificate used by the HTTPS protocol. This parameter is not required if **https_status** is set to **0**. The value is in PEM format. This parameter is required if **https_status** is set to **1** or **2** and you configure the certificate for the first time.
  --https.certificate_type
    optional    integer    body    Specifies the certificate type. Possible values: **1** (Huawei-managed certificate) and **0** (your own certificate). Default value: **0**.
  --https.force_redirect_config.redirect_type
    optional    string    body    Specifies the protocol to which requests are forcibly redirected. Possible values: **http** and **https**.
  --https.force_redirect_config.switch
    optional    integer    body    Specifies whether to enable forcible redirect. Possible values: **1** (enabled) and **0** (disabled).
  --https.force_redirect_https
    optional    integer    body    Specifies whether to forcibly redirect requests to HTTPS. Possible values: **0** (no) and **1** (yes). You are advised to use **force_redirect_config** to configure the settings.
  --https.http2
    optional    integer    body    Specifies whether to use HTTP/2. Possible values: **1** (yes) and **0** (no).
  --https.private_key
    optional    string    body    Specifies the private key used by the HTTPS protocol. This parameter is not required if **https_status** is set to **0**. The value is in PEM format. This parameter is required if **https_status** is set to **1** or **2** and you configure the certificate for the first time.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CDN UpdateHttpsInfo/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CDN UpdateHttpsInfo/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "https": {
      "cert_name": "string",
      "certificate": "string",
      "certificate_type": 0,
      "force_redirect_config": {
        "redirect_type": "string",
        "switch": 0
      },
      "force_redirect_https": 0,
      "http2": 0,
      "https_status": 0,
      "private_key": "string"
    }
  },
  "path": {
    "domain_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CDN UpdateHttpsInfo/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  https.https_status
    integer    Specifies whether to enable HTTPS. Possible values:
     **0**: Disable HTTPS. The certificate and private key are not required.
     **1**: Enable HTTPS and select **Same as user** for **Origin Protocol** on the CDN console.
     **2**: Enable HTTPS and select **HTTP** for **Origin Protocol** on the CDN console.
     **3**: Enable HTTPS and select **HTTPS** for **Origin Protocol** on the CDN console.
     The certificate and private key are required when HTTPS is enabled.
  https.cert_name
    string    Specifies the certificate name. The value contains 3 to 32 characters.
  https.certificate
    string    Specifies the certificate body.
  https.private_key
    string    Specifies the private key used by the HTTPS protocol. This parameter is not required if **https_status** is set to **0**. The value is in PEM coding format.
  https.certificate_type
    integer    Specifies the certificate type. Possible values: **1** (Huawei-managed certificate) and **0** (your own certificate).
  https.force_redirect_https
    integer    Specifies whether forcible redirect is enabled. Possible values: **1** (yes) and **0** (no).
  https.force_redirect_config.switch
    integer    Specifies whether to enable forcible redirect. Possible values: **1** (enabled) and **0** (disabled).
  https.force_redirect_config.redirect_type
    string    Specifies the protocol to which requests are forcibly redirected. Possible values: **http** and **https**.
  https.http2
    integer    Specifies whether to use HTTP/2. Possible values: **1** (yes) and **0** (no).
  https.expiration_time
    integer    Specifies the time when the certificate expires.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "https": {
    "cert_name": "cdn_test_cert",
    "certificate": "-----BEGIN CERTIFICATE----------END CERTIFICATE-----",
    "certificate_type": 0,
    "expiration_time": 1636183290000,
    "force_redirect_config": {
      "redirect_type": "http",
      "switch": 1
    },
    "force_redirect_https": 2,
    "http2": 0,
    "https_status": 2,
    "private_key": ""
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

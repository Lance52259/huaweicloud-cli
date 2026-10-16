# ShowHttpInfo

This API is used to query a certificate of an accelerated domain name.

- Service: CDN (CDN)
- API Version: v1
- Request: `GET /v1.0/cdn/domains/{{domain_id}}/https-info`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    required    string    path    Domain name ID.
  --enterprise_project_id
    optional    string    query    Enterprise project that the resource belongs to. This parameter is valid only when the enterprise project function is enabled. The value **all** indicates all projects. This parameter is mandatory when you use an IAM user to call this API.
    
    Obtain the enterprise project ID by calling the ListEnterpriseProject API of Enterprise Project Management Service (EPS).
```

## Examples

```bash
hcloud CDN ShowHttpInfo/v1 --cli-profile=profileName --domain_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
    "force_redirect_https": 1,
    "http2": 0,
    "https_status": 2,
    "private_key": ""
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

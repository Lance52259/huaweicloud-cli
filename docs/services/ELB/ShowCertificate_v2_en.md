# ShowCertificate

This API is used to query details of a specific SSL certificate.

- Service: ELB (ELB)
- API Version: v2
- Request: `GET /v2/{{project_id}}/elb/certificates/{{certificate_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --certificate_id
    required    string    path    Specifies the certificate ID.
```

## Examples

```bash
hcloud ELB ShowCertificate/v2 --cli-profile=profileName --project_id=value --certificate_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Specifies the SSL certificate ID.
  tenant_id
    string    Specifies the ID of the project where the SSL certificate is used.
  admin_state_up
    boolean    Specifies the administrative status of the SSL certificate. This parameter is not supported currently.
  name
    string    Specifies the SSL certificate name.
  description
    string    Specifies supplementary information about the SSL certificate.
  type
    string    Specifies the SSL certificate type. The value can be **server** or **client**. **server** indicates server certificates, and **client** indicates CA certificates.
  domain
    string    Specifies the domain name associated with the server certificate. This parameter is valid only when **type** is set to **server**.
  private_key
    string    Specifies the private key of the server certificate. This parameter is valid and mandatory only when **type** is set to **server**.
  certificate
    string    If **type** is set to **server**, this parameter indicates the public key of the server certificate. If **type** is set to **client**, this parameter indicates the CA certificate for authenticating the client certificate.
  expire_time
    string    Specifies the time when the certificate expires.
    The UTC time is in *yyyy-MM-dd HH:mm:ss* format, for example, 2020-05-28 08:30:09.
  create_time
    string    Specifies the time when the SSL certificate was created.
    The UTC time is in *yyyy-MM-dd HH:mm:ss* format, for example, 2020-05-28 08:30:09.
  update_time
    string    Specifies the time when the SSL certificate was updated.
    The UTC time is in *yyyy-MM-dd HH:mm:ss* format, for example, 2020-05-28 08:30:09.
  source
    string    Specifies the source of the certificate.
    Constraints: If **scm_certificate_id** is not left blank and **source** is not specified, the default value is **scm**.
    Value range: N/A
    Default value: If **scm_certificate_id** is not left blank and **source** is not specified, the default value is **scm**. In other cases, this parameter is left blank by default.
  protection_status
    string    Specifies the protection status. 
    Constraints: None
    Value options:
    + **nonProtection**: The load balancer is not protected.
    + **consoleProtection**: **Modification Protection** is enabled on the console.
    Default value: **nonProtection**
  protection_reason
    string    Specifies why the modification protection is enabled.
    
    Note: This parameter is valid only when **protection_status** is set to **consoleProtection**. 
    Value range: N/A
    Default value: left blank
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "admin_state_up": true,
  "certificate": "-----BEGIN CERTIFICATE-----MIICuzCCAaMCBHJWYb0wDQYJKoZIhvcNAQEFBQAwGTEXMBUGA1UEAwwOd3d3Lmh1YXdlaS5jb20wHhcNMjAwNTI3MDQxMDMxWhcNNDAwNTIyMDQxMDMxWjAZMRcwFQYDVQQDDA53d3cuaHVhd2VpLmNvbTCLw4mnpeVvDRVFHujc6gXGTzIKLauHNT9WoylyCK1XwiVTvcqTN15wrjVxj2z4A26afYMtCXO4y+p5+gzSTGw/+gIlIS1oe4fc58eeXa6Z6XbiOg2619NUnduYj6Pg+g3ZRmDJbRvO38QaWTuCYX3dv8CAwEAAaMQMA4wDAYDVR0TAQH/BAIwADANBgkqhkiG9w0BAQUFAAOCAQEACMHGGnFAALqzjaKZEGn6Fw+OO4t8EWKi1o2NcDhJooPQMTbSBWyJ9QlIldDJdrQ1nluK0kjwYXUyuNGcOOfZOjh3YqFSWwKAYw33Sik8zzTBY/jhtUXqMn+NY5b/RSnOndqCrmZitb8uzlFjZnxNQ6cg1htAJvXFFfaFsPHd98kaI9nyXn/OFYe3xe+Nj+Q/EcxM0KMeXy8jTyY7XzJ1oaDEDi5LxWQqgorTHy0/edCBKzSLz7fbSBNHkTvK39pfSDRYkhZU+h8xDCMgupPDbQzH94v4emlG7J3l5V5h61mIKK+zBq1Mb7Mak4pOdGIxrM2A1C4eB8T/BoETOaHtzQ==-----END CERTIFICATE-----",
  "create_time": "2020-05-28 08:30:09",
  "description": "",
  "domain": null,
  "expire_time": "2040-05-22 04:10:31",
  "id": "14aaf48b2f834c2c98cafc65513f7f24",
  "name": "cetificate-server",
  "private_key": "-----BEGIN PRIVATE KEY-----******-----END PRIVATE KEY-----",
  "tenant_id": "060576782912242762f9ec014dd2f1148",
  "type": "server",
  "update_time": "2020-05-28 08:30:09"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

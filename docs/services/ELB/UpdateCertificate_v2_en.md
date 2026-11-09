# UpdateCertificate

This API is used to update a specific SSL certificate.

- Service: ELB (ELB)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/elb/certificates/{{certificate_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --certificate_id
    required    string    path    Specifies the SSL certificate ID.
  --admin_state_up
    optional    boolean    body    Specifies the administrative status of the SSL certificate.
    
    The value can be **true** or **false**.
    
    This parameter is reserved. The value can only be **true**.
  --certificate
    optional    string    body    Specifies the SSL certificate.
    The value can contain a maximum of 65,536 characters.
    It supports certificate chains with a maximum of 11 layers (including certificates and certificate chains).
  --description
    optional    string    body    Specifies supplementary information about the SSL certificate.
    
    The value contains a maximum of 255 characters.
  --domain
    optional    string    body    Specifies the domain name associated with the server certificate.The value can contain 0 to 1,024 characters.A common domain name consists of several labels separated by periods (.). Each label can contain a maximum of 63 characters, including letters, digits, and hyphens (-), and must start and end with a letter or digit.The first label of a wildcard domain name must be an asterisk (*). Other restrictions are the same as those of a common domain name. For example, a wildcard domain name can be *.domain.com, not *my.domain.com.This parameter is valid only when **type** is set to **server**.
  --name
    optional    string    body    Specifies the SSL certificate name.
    
    The value contains a maximum of 255 characters.
  --private_key
    optional    string    body    Specifies the private key of the server certificate.
    
    The private key is in PEM format.
    The value can contain a maximum of 8,192 characters.
  --protection_reason
    optional    string    body    Specifies why the modification protection is enabled.
    
    Note: This parameter is valid only when **protection_status** is set to **consoleProtection**. 
    Value range: N/A
    Default value: left blank
  --protection_status
    optional    string    body    Specifies the protection status. 
    Constraints: None
    Value options:
    + **nonProtection**: The load balancer is not protected.
    + **consoleProtection**: **Modification Protection** is enabled on the console.
    Default value: **nonProtection**
  --source
    optional    string    body    Specifies the source of the certificate.
    Constraints: If **scm_certificate_id** is not left blank and **source** is not specified, the default value is **scm**.
    Value range: N/A
    Default value: If **scm_certificate_id** is not left blank and **source** is not specified, the default value is **scm**. In other cases, this parameter is left blank by default.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ELB UpdateCertificate/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ELB UpdateCertificate/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "admin_state_up": true,
    "certificate": "string",
    "description": "string",
    "domain": "string",
    "name": "string",
    "private_key": "string",
    "protection_reason": "string",
    "protection_status": "nonProtection",
    "source": "string"
  },
  "path": {
    "certificate_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ELB UpdateCertificate/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
  "certificate": "MIICwjCCAaoCAQAwTzELMAkGA1UEBhMCY24xCzAJBgNVBAgMAmdkMQswCQYDVQQH\n\nDAJ6czELMAkGA1UECgwCaHcxCzAJBgNVBAsMAnpyMQwwCgYDVQQDDANlbGIwggEi\n\nMA0GCSqGSIb3DQEBAQUAA4IBDwAwggEKAoIBAQC4QP+k8uSHLy0GdfvtoExR3U5/\n\n/TcvwQx26/Yno+//UuEak/D/nbpyji2z3WuicerDxQW8YE05uRKHJf8zCLyrIyZN\n\nMM2AfD8ItFiad5U+gNEwTC3xZu3v0gxfLRDtLrDeECcwbE4vSDt+UEJimg7inu35\n\n9ATGaFVqFVCmh+0Uqi6HDXuvVyb2sWygOqg+OFp1P2MuLvirbp0ItmYSA48Kc0Bx\n\ncH2TEPrkk7NodETvoTAPJfvZYrzDMAi2fybZH++bsoxyG1e+Q18i3dQdrZo0bohC\n\n4aB/3znaK701yElP1vngvn4enGXXcZnpaZVIlbBoF1myPBj3U7LkvZb97JJhAgMB\n\nAAGgLjAVBgkqhkiG9w0BCQIxCAwGaHVhd2VpMBUGCSqGSIb3DQEJBzEIDAZodWF3\n\nZWkwDQYJKoZIhvcNAQELBQADggEBADUqR2rPc/TpjZ34G7QSPWDM7SWCbu3iSwsp\n\nFu45+E6qaLXESIEHtJZg9EHzyAP7QCzK7at/QK5RsAdhj9lc8MDfW3AbGEwKNK5d\n\nl6WDN7A3nI7HGcW0nKgGcW4fEo6Gyljxo8eUsR82HGo64pfWHbnjZYIRt06FF2pC\n\nOqJV6aM84og8bheIweuP6KB2Vjc6WvAQxCOfesYhBYXv8PYrqTSVHk0Cb/Yu0q3B\n\naOfl2pAZHc6JkvKSWZ7QigW7WO2CVrXEcn6Nf1Gn6pjxEti6TVyuvUi2DJ9Gb8U3\n\nWF6hEFN4xaagLHcc5XhIVXK/xheT48G+Oh2BfUwy7mWwKbqrrN0=",
  "create_time": "2017-02-25 09:35:27",
  "description": "description for certificate",
  "domain": "www.elb.com",
  "id": "23ef9aad4ecb463580476d324a6c71af",
  "name": "https_certificate",
  "private_key": "-----BEGIN RSA PRIVATE KEY-----\nProc-Type: 4,ENCRYPTED\nDEK-Info: AES-256-CBC,******\n-----END RSA PRIVATE KEY-----",
  "type": "server",
  "update_time": "2017-02-25 09:35:27"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# ListCertificates

This API is used to query the certificate. Filter query and pagination query are supported.

- Service: ELB (ELB)
- API Version: v2
- Request: `GET /v2/{{project_id}}/elb/certificates`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --certificate
    optional    string    query    Specifies the public key of the server certificate or CA certificate used to authenticate the client. **type** determines whether a public key or CA certificate is required. Both types of certificates are in PEM format.
  --description
    optional    string    query    Specifies the supplementary information about the SSL certificate.
  --domain
    optional    string    query    Specifies the domain name associated with the server certificate.The value can contain 0 to 1,024 characters.A common domain name consists of several labels separated by periods (.). Each label can contain a maximum of 63 characters, including letters, digits, and hyphens (-), and must start and end with a letter or digit.The first label of a wildcard domain name must be an asterisk (*). Other restrictions are the same as those of a common domain name. For example, a wildcard domain name can be *.domain.com, not *my.domain.com.This parameter is valid only when **type** is set to **server**.
  --id
    optional    string    query    Specifies the SSL certificate ID.
  --limit
    optional    integer    query    Specifies the number of records on each page.
    The value ranges from **0** to **intmax**.
  --marker
    optional    string    query    Specifies the resource ID of pagination query. If the parameter is left blank, only resources on the first page are queried.
    This parameter takes effect only when it is used together with **limit**.
  --name
    optional    string    query    Specifies the SSL certificate name.
  --page_reverse
    optional    string    query    Specifies the page direction. The value can be **true** or **false**, and the default value is **false**. The last page in the list requested with **page_reverse** set to **false** will not contain the "next" link, and the last page in the list requested with **page_reverse** set to **true** will not contain the "previous" link.
    This parameter takes effect only when it is used together with **limit**.
  --private_key
    optional    string    query    Specifies the private key of the server in PEM format.
  --protection_reason
    optional    string    query    Specifies why the modification protection is enabled.
    
    Note: This parameter is valid only when **protection_status** is set to **consoleProtection**. 
    Value range: N/A
    Default value: left blank
  --protection_status
    optional    string    query    Specifies the protection status. 
    Constraints: None
    Value options:
    + **nonProtection**: The load balancer is not protected.
    + **consoleProtection**: **Modification Protection** is enabled on the console.
    Default value: **nonProtection**
  --source
    optional    string    query    Specifies the source of the certificate.
    Constraints: If **scm_certificate_id** is not left blank and **source** is not specified, the default value is **scm**.
    Value range: N/A
    Default value: If **scm_certificate_id** is not left blank and **source** is not specified, the default value is **scm**. In other cases, this parameter is left blank by default.
  --type
    optional    string    query    Specifies the SSL certificate type. The value can be **server** or **client**. **server** (default): server certificate; **client**: client certificate.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ELB ListCertificates/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ELB ListCertificates/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "certificate": "value",
    "description": "value",
    "domain": "value",
    "id": "value",
    "limit": 1,
    "marker": "value",
    "name": "value",
    "page_reverse": "value",
    "private_key": "value",
    "protection_reason": "value",
    "protection_status": "value",
    "source": "value",
    "type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ELB ListCertificates/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  certificates.[N].id
    string    Specifies the SSL certificate ID.
  certificates.[N].tenant_id
    string    Specifies the ID of the project where the SSL certificate is used.
  certificates.[N].admin_state_up
    boolean    Specifies the administrative status of the SSL certificate. This parameter is not supported currently.
  certificates.[N].name
    string    Specifies the SSL certificate name.
  certificates.[N].description
    string    Specifies supplementary information about the SSL certificate.
  certificates.[N].type
    string    Specifies the SSL certificate type. The value can be **server** or **client**. **server** indicates server certificates, and **client** indicates CA certificates.
  certificates.[N].domain
    string    Specifies the domain name associated with the server certificate. This parameter is valid only when **type** is set to **server**.
  certificates.[N].private_key
    string    Specifies the private key of the server certificate. This parameter is valid and mandatory only when **type** is set to **server**.
  certificates.[N].certificate
    string    If **type** is set to **server**, this parameter indicates the public key of the server certificate. If **type** is set to **client**, this parameter indicates the CA certificate for authenticating the client certificate.
  certificates.[N].expire_time
    string    Specifies the time when the certificate expires.
    The UTC time is in *yyyy-MM-dd HH:mm:ss* format, for example, 2020-05-28 08:30:09.
  certificates.[N].create_time
    string    Specifies the time when the SSL certificate was created.
    The UTC time is in *yyyy-MM-dd HH:mm:ss* format, for example, 2020-05-28 08:30:09.
  certificates.[N].update_time
    string    Specifies the time when the SSL certificate was updated.
    The UTC time is in *yyyy-MM-dd HH:mm:ss* format, for example, 2020-05-28 08:30:09.
  certificates.[N].source
    string    Specifies the source of the certificate.
    Constraints: If **scm_certificate_id** is not left blank and **source** is not specified, the default value is **scm**.
    Value range: N/A
    Default value: If **scm_certificate_id** is not left blank and **source** is not specified, the default value is **scm**. In other cases, this parameter is left blank by default.
  certificates.[N].protection_status
    string    Specifies the protection status. 
    Constraints: None
    Value options:
    + **nonProtection**: The load balancer is not protected.
    + **consoleProtection**: **Modification Protection** is enabled on the console.
    Default value: **nonProtection**
  certificates.[N].protection_reason
    string    Specifies why the modification protection is enabled.
    
    Note: This parameter is valid only when **protection_status** is set to **consoleProtection**. 
    Value range: N/A
    Default value: left blank
  instance_num
    integer    Specifies the number of certificates.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "certificates": [
    {
      "certificate": "MIICwjCCAaoCAQAwTzELMAkGA1UEBhMCY24xCzAJBgNVBAgMAmdkMQswCQYDVQQHDAJ6czELMAkGA1UECgwCaHcxCzAJBgNVBAsMAnpyMQwwCgYDVQQDDANlbGIwggEiMA0GCSqGSIb3DQEBAQUAA4IBDwAwggEKAoIBAQC4QP+k8uSHLy0GdfvtoExR3U5//TcvwQx26/Yno+//UuEak/D/nbpyji2z3WuicerDxQW8YE05uRKHJf8zCLyrIyZNMM2AfD8ItFiad5U+gNEwTC3xZu3v0gxfLRDtLrDeECcwbE4vSDt+UEJimg7inu359ATGaFVqFVCmh+0Uqi6HDXuvVyb2sWygOqg+OFp1P2MuLvirbp0ItmYSA48Kc0BxcH2TEPrkk7NodETvoTAPJfvZYrzDMAi2fybZH++bsoxyG1e+Q18i3dQdrZo0bohC4aB/3znaK701yElP1vngvn4enGXXcZnpaZVIlbBoF1myPBj3U7LkvZb97JJhAgMBAAGgLjAVBgkqhkiG9w0BCQIxCAwGaHVhd2VpMBUGCSqGSIb3DQEJBzEIDAZodWF3ZWkwDQYJKoZIhvcNAQELBQADggEBADUqR2rPc/TpjZ34G7QSPWDM7SWCbu3iSwspFu45+E6qaLXESIEHtJZg9EHzyAP7QCzK7at/QK5RsAdhj9lc8MDfW3AbGEwKNK5dl6WDN7A3nI7HGcW0nKgGcW4fEo6Gyljxo8eUsR82HGo64pfWHbnjZYIRt06FF2pCOqJV6aM84og8bheIweuP6KB2Vjc6WvAQxCOfesYhBYXv8PYrqTSVHk0Cb/Yu0q3BaOfl2pAZHc6JkvKSWZ7QigW7WO2CVrXEcn6Nf1Gn6pjxEti6TVyuvUi2DJ9Gb8U3WF6hEFN4xaagLHcc5XhIVXK/xheT48G+Oh2BfUwy7mWwKbqrrN0=",
      "create_time": "2017-02-25 09:35:27",
      "description": "description for certificate",
      "domain": "www.elb.com",
      "id": "23ef9aad4ecb463580476d324a6c71af",
      "name": "https_certificate",
      "private_key": "-----BEGIN RSA PRIVATE KEY-----Proc-Type: 4,ENCRYPTEDDEK-Info: AES-256-CBC,******-----END RSA PRIVATE KEY-----",
      "type": "server",
      "update_time": "2017-02-25 09:35:27"
    }
  ],
  "instance_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

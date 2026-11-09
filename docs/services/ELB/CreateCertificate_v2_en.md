# CreateCertificate

This API is used to create an SSL certificate. After an SSL certificate is bound to a listener, the load balancer authenticates the client using this certificate, and backend servers can establish secure and reliable HTTP connections with the client.

- Service: ELB (ELB)
- API Version: v2
- Request: `POST /v2/{{project_id}}/elb/certificates`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --certificate
    required    string    body    Specifies the public key of the server certificate or CA certificate used to authenticate the client. The value of **type** determines whether a public key or CA certificate is required.
    The certificate is in PEM format.
  --admin_state_up
    optional    boolean    body    Specifies the administrative status of the certificate.
    The value can be **true** or **false**.
    This parameter is reserved, and the default value is **true**.
  --description
    optional    string    body    Specifies supplementary information about the SSL certificate. The value contains a maximum of 255 characters.
  --domain
    optional    string    body    Specifies the domain name associated with the server certificate.The value can contain 0 to 1,024 characters.A common domain name consists of several labels separated by periods (.). Each label can contain a maximum of 63 characters, including letters, digits, and hyphens (-), and must start and end with a letter or digit.The first label of a wildcard domain name must be an asterisk (*). Other restrictions are the same as those of a common domain name. For example, a wildcard domain name can be *.domain.com, not *my.domain.com.This parameter is valid only when **type** is set to **server**.
  --enterprise_project_id
    optional    string    body    Specifies the enterprise project ID. 
    + **all_granted_eps**: Resources in all enterprise projects are queried. 
    + **0**: resources in the default or specific enterprise project are queried.
  --name
    optional    string    body    Specifies the SSL certificate name. The value contains a maximum of 255 characters.
  --private_key
    optional    string    body    Specifies the private key of the server certificate.
    The private key is in PEM format.
    This parameter is valid and mandatory only when **type** is set to **server**.
    This parameter is invalid only when **type** is set to **client**.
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
  --type
    optional    string    body    Specifies the SSL certificate type. The default value is **server**.
    Values:
    **server**: server certificate
    **client**: client certificate
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ELB CreateCertificate/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ELB CreateCertificate/v2 --skeleton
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
    "enterprise_project_id": "string",
    "name": "string",
    "private_key": "string",
    "protection_reason": "string",
    "protection_status": "nonProtection",
    "source": "string",
    "type": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ELB CreateCertificate/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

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

### Successful response example (HTTP 201)

```json
{
  "certificate": "-----BEGIN CERTIFICATE-----\r\nMIIDpTCCAo2gAwIBAgIJAKdmmOBYnFvoMA0GCSqGSIb3DQEBCwUAMGkxCzAJBgNV\r\nBAYTAnh4MQswCQYDVQQIDAJ4eDELMAkGA1UEBwwCeHgxCzAJBgNVBAoMAnh4MQsw\r\nCQYDVQQLDAJ4eDELMAkGA1UEAwwCeHgxGTAXBgkqhkiG9w0BCQEWCnh4QDE2My5j\r\nb20wHhcNMTcxMjA0MDM0MjQ5WhcNMjAxMjAzMDM0MjQ5WjBpMQswCQYDVQQGEwJ4\r\neDELMAkGA1UECAwCeHgxCzAJBgNVBAcMAnh4MQswCQYDVQQKDAJ4eDELMAkGA1UE\r\nCwwCeHgxCzAJBgNVBAMMAnh4MRkwFwYJKoZIhvcNAQkBFgp4eEAxNjMuY29tMIIB\r\nIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEAwZ5UJULAjWr7p6FVwGRQRjFN\r\n2s8tZ/6LC3X82fajpVsYqF1xqEuUDndDXVD09E4u83MS6HO6a3bIVQDp6/klnYld\r\niE6Vp8HH5BSKaCWKVg8lGWg1UM9wZFnlryi14KgmpIFmcu9nA8yV/6MZAe6RSDmb\r\n3iyNBmiZ8aZhGw2pI1YwR+15MVqFFGB+7ExkziROi7L8CFCyCezK2/oOOvQsH1dz\r\nQ8z1JXWdg8/9Zx7Ktvgwu5PQM3cJtSHX6iBPOkMU8Z8TugLlTqQXKZOEgwajwvQ5\r\nmf2DPkVgM08XAgaLJcLigwD513koAdtJd5v+9irw+5LAuO3JclqwTvwy7u/YwwID\r\nAQABo1AwTjAdBgNVHQ4EFgQUo5A2tIu+bcUfvGTD7wmEkhXKFjcwHwYDVR0jBBgw\r\nFoAUo5A2tIu+bcUfvGTD7wmEkhXKFjcwDAYDVR0TBAUwAwEB/zANBgkqhkiG9w0B\r\nAQsFAAOCAQEAWJ2rS6Mvlqk3GfEpboezx2J3X7l1z8Sxoqg6ntwB+rezvK3mc9H0\r\n83qcVeUcoH+0A0lSHyFN4FvRQL6X1hEheHarYwJK4agb231vb5erasuGO463eYEG\r\nr4SfTuOm7SyiV2xxbaBKrXJtpBp4WLL/s+LF+nklKjaOxkmxUX0sM4CTA7uFJypY\r\nc8Tdr8lDDNqoUtMD8BrUCJi+7lmMXRcC3Qi3oZJW76ja+kZA5mKVFPd1ATih8TbA\r\ni34R7EQDtFeiSvBdeKRsPp8c0KT8H1B4lXNkkCQs2WX5p4lm99+ZtLD4glw8x6Ic\r\ni1YhgnQbn5E0hz55OLu5jvOkKQjPCW+8Kg==\r\n-----END CERTIFICATE-----",
  "create_time": "2017-12-04 06:49:13",
  "description": "description for certificate",
  "domain": "www.elb.com",
  "id": "3d8a7a02f87a40ed931b719edfe75451",
  "name": "https_certificate",
  "private_key": "-----BEGIN RSA PRIVATE KEY-----\r\n******\r\n-----END RSA PRIVATE KEY-----",
  "tenant_id": "930600df07ac4f66964004041bd3deaf",
  "type": "server",
  "update_time": "2017-12-04 06:49:13"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

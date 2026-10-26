# ListCertificates

This API is used to query the certificates used by the load balancer.

- Service: ELB (ELB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/elb/certificates`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --admin_state_up
    optional    boolean    query    **Definition**: Specifies the administrative status of the certificate. 
    
    **Constraints**: N/A
    
    **Range**:
    - **true**: The certificate is available.
    - **false**: The certificate is unavailable.
    
    **Default value**: N/A
  --common_name
    optional    array<string>    query    **Definition**: Specifies the primary domain name of the certificate.
    Multiple domain names can be used for query in the format of *common_name=xxx&common_name=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --description
    optional    array<string>    query    **Definition**: Provides supplementary information about the certificate.
    Multiple descriptions can be used for query in the format of *description=xxx&description=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --domain
    optional    array<string>    query    **Definition**: Specifies the domain names used by the server certificate. 
    Multiple domain names can be used for query in the format of *domain=xxx&domain=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --enterprise_project_id
    optional    array<string>    query    **Definition**: Specifies the ID of the enterprise project.
    Multiple values can be used for query in the format of:
    *enterprise_project_id=xxx&enterprise_project_id=xxx*.
    
    **Constraints**:
    + If **enterprise_project_id** is not specified, resources in all enterprise projects are queried by default. Fine-grained authorization is performed. The **elb:certificates:list** permission must be assigned to the user group.
    + If **enterprise_project_id** is specified, the value can be a specific enterprise project ID or **all_granted_eps**. If the value is a specific enterprise project ID, only resources in the enterprise project are queried. If the value is **all_granted_eps**, resources in the enterprise projects with the **elb:certificates:list** permission are queried.
    
    **Range**: N/A
    
    **Default value**: N/A
  --fingerprint
    optional    array<string>    query    **Definition**: Specifies the fingerprint of the certificate.
    Multiple fingerprints can be used for query in the format of *fingerprint=xxx&fingerprint=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --id
    optional    array<string>    query    **Definition**: Specifies the certificate ID.
    Multiple IDs can be used for query in the format of *id=xxx&id=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --limit
    optional    integer    query    **Definition**: Specifies the number of records returned on each page.
    
    **Constraints**: N/A
    
    **Range**: 0 to 2000
    
    **Default value**: 2000
  --marker
    optional    string    query    **Definition**: Specifies the ID of the last record on the previous page.
    
    **Constraints**:
    + This parameter must be used together with **limit**.
    + If the parameter is not specified, only resources on the first page are queried.
    + This parameter cannot be left blank or set to an invalid ID.
    
    **Range**: N/A
    
    **Default value**: N/A
  --name
    optional    array<string>    query    **Definition**: Specifies the certificate name.
    Multiple names can be used for query in the format of *name=xxx&name=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --page_reverse
    optional    boolean    query    **Definition**: Specifies whether to use reverse query.
    
    **Constraints**:
    + This parameter must be used together with **limit**.
    + If **page_reverse** is set to **true** and you want to query the resources on the previous page, set the value of **marker** to the value of **previous_marker**.
    
    **Range**:
    + **true**: Query resources on the previous page.
    + **false**: Query resources on the next page.
    
    **Default value**: **false**
  --protection_reason
    optional    array<string>    query    **Definition**: Specifies why modification protection is enabled.
    Multiple values can be used for query in the format of *protection_reason=xxx&protection_reason=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --protection_status
    optional    array<string>    query    **Definition**: Specifies the protection status.
    Multiple statuses can be used for query in the format of *protection_status=xxx&protection_status=xxx*.
    
    **Constraints**: N/A
    
    **Range**:
    - **nonProtection**: The resource is not protected.
    - **consoleProtection**: Modification is not allowed on the console.
    
    **Default value**: N/A
  --scm_certificate_id
    optional    array<string>    query    **Definition**: Specifies the ID of the certificate managed on Cloud Certificate & Manager (CCM).
    Multiple IDs can be used for query in the format of *scm_certificate_id=xxx&scm_certificate_id=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --source
    optional    array<string>    query    **Definition**: Specifies the source of the certificate.
    Multiple sources can be used for query in the format of *source=xxx&source=xxx*.
    
    **Constraints**: N/A
    
    **Range**:
    - **scm**: certificates from CCM
    - If this parameter is left blank, self-signed certificates will be used.
    
    **Default value**: N/A
  --type
    optional    array<string>    query    **Definition**: Specifies the certificate type.
    Multiple types can be used for query in the format of *type=xxx&type=xxx*.
    
    **Constraints**: N/A
    
    **Range**:
    - **server**: server certificates
    - **client** CA certificates
    - **server_sm**: server SM certificates
    
    **Default value**: N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ELB ListCertificates/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ELB ListCertificates/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "admin_state_up": true,
    "common_name": [
      "value1"
    ],
    "description": [
      "value1"
    ],
    "domain": [
      "value1"
    ],
    "enterprise_project_id": [
      "value1"
    ],
    "fingerprint": [
      "value1"
    ],
    "id": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "name": [
      "value1"
    ],
    "page_reverse": true,
    "protection_reason": [
      "value1"
    ],
    "protection_status": [
      "value1"
    ],
    "scm_certificate_id": [
      "value1"
    ],
    "source": [
      "value1"
    ],
    "type": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ELB ListCertificates/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    **Definition**: Specifies the request ID.
    
    **Range**: The value is automatically generated, and can contain characters including digits, lowercase letters, and hyphens (-).
  page_info.previous_marker
    string    **Definition**: Specifies the ID of the first record in the pagination query result. If **page_reverse** is set to **true**, this parameter is used together to query resources on the previous page.
    
    **Range**: N/A
  page_info.next_marker
    string    **Definition**: Specifies the ID of the last record in the pagination query result. It is usually used to query resources on the next page.
    
    **Range**: N/A
  page_info.current_count
    integer    **Definition**: Specifies the number of records returned on the current page.
    
    **Range**: N/A
  certificates.[N].admin_state_up
    boolean    **Definition**: Specifies the administrative status of the certificate. This parameter does not take effect whether it is set to **true** or **false**.
    
    **Range**:
    - **true**: The certificate is available.
    - **false**: The certificate is unavailable.
  certificates.[N].certificate
    string    **Definition**: Specifies the certificate content.
    It supports certificate chains with a maximum of 11 layers (including certificates and certificate chains).
    
    **Range**: The value must be PEM encoded, and can contain a maximum of 20,000 characters.
  certificates.[N].description
    string    **Definition**: Provides supplementary information about the certificate.
    
    **Range**: 0 to 255 characters.
  certificates.[N].domain
    string    **Definition**: Specifies the domain names used by the server certificate.
    
    **Range**: The value can contain 0 to 10,000 characters and consists of multiple common domain names or wildcard domain names separated by commas. A maximum of 100 domain names are allowed.
    - A common domain name consists of several labels separated by periods (.). Each label can contain a maximum of 63 characters, including letters, digits, and hyphens (-), and must start and end with a letter or digit. Example: www.test.com.
    - A wildcard domain name is a domain name that starts with \*. Example: \*.test.com
  certificates.[N].id
    string    **Definition**: Specifies the certificate ID.
    
    **Range**: The value consists of 32 digits and lowercase letters.
  certificates.[N].name
    string    **Definition**: Specifies the certificate name.
    
    **Range**: 0 to 255 characters.
  certificates.[N].private_key
    string    **Definition**: Specifies the private key of the server certificate.
    
    **Range**: The value must be PEM encoded, and can contain a maximum of 8,192 characters.
  certificates.[N].type
    string    **Definition**: Specifies the certificate type.
    
    **Range**:
    - **server**: server certificates
    - **client** CA certificates
    - **server_sm**: server SM certificates
  certificates.[N].created_at
    string    **Definition**: Specifies the creation time.
    
    **Range**: The value must be a UTC time in the *yyyy-MM-dd'T'HH:mm:ss'Z'* format.
  certificates.[N].updated_at
    string    **Definition**: Specifies the update time.
    
    **Range**: The value must be a UTC time in the *yyyy-MM-dd'T'HH:mm:ss'Z'* format.
  certificates.[N].expire_time
    string    **Definition**: Specifies the time when the certificate expires.
    
    **Range**: The value must be a UTC time in the *yyyy-MM-dd'T'HH:mm:ss'Z'* format.
  certificates.[N].project_id
    string    **Definition**: Specifies the project ID. For details about how to obtain a project ID, see [Obtaining a Project ID](elb_fl_0008.xml).
    
    **Range**: The value can contain a maximum of 32 characters, including digits and lowercase letters.
  certificates.[N].enc_certificate
    string    **Definition**: Specifies the content of the server SM certificate.
    It supports certificate chains with a maximum of 11 layers (including certificates and certificate chains).
    
    **Range**: The value must be PEM encoded, and can contain a maximum of 20,000 characters.
  certificates.[N].enc_private_key
    string    **Definition**: Specifies the private key of the server SM certificate.
    
    **Range**: The value must be PEM encoded, and can contain a maximum of 8,192 characters.
  certificates.[N].scm_certificate_id
    string    **Definition**: Specifies the ID of the certificate managed on Cloud Certificate & Manager (CCM).
    
    **Range**: N/A
  certificates.[N].common_name
    string    **Definition**: Specifies the primary domain name of the certificate.
    
    **Range**: N/A
  certificates.[N].fingerprint
    string    **Definition**: Specifies the fingerprint of the certificate.
    
    **Range**: N/A
  certificates.[N].subject_alternative_names.[N]
    array<string>    **Definition**: Specifies all the domain names of the certificate. 
    
    **Range**: N/A
  certificates.[N].source
    string    **Definition**: Specifies the source of the certificate.
    
    **Range**:
    - **scm**: certificates from CCM
    - If this parameter is left blank, self-signed certificates will be used.
  certificates.[N].protection_status
    string    **Definition**: Specifies the protection status.
    
    **Range**:
    - **nonProtection**: The resource is not protected.
    - **consoleProtection**: Modification is not allowed on the console.
  certificates.[N].protection_reason
    string    **Definition**: Specifies why modification protection is enabled.
    
    **Range**: N/A
  certificates.[N].enterprise_project_id
    string    **Definition**: Specifies the ID of the enterprise project.
    
    **Range**:
    - **0**: The resource belongs to the default enterprise project.
    - A string in UUID format indicates a non-default enterprise project.
    
    [This parameter is unsupported. Please do not use it.](tag:dt,hcso_dt)
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "certificates": [
    {
      "admin_state_up": true,
      "certificate": "-----BEGIN CERTIFICATE-----MIIC4TCCAcmgAwIBAgICEREwDQYJKoZIhvcNAQELBQAwFzEVMBMGA1UEAxMMTXlDb21wYW55IENBMB4XDTE4MDcwMjEzMjU0N1oXDTQ1MTExNzEzMjU0N1owFDESMBAGA1UEAwwJbG9jYWxob3N0MIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEA0FQGzi3ucTX+DNud1p/b4XVM6I3rY7+Cfge5GMLDIUXIHXCfCgp19Z3807yNpLF5U0NqPQZKUrZz3rQeLN9mYiUTJZPutYlFDDbB8CtlgV+eyU9yYJslWx/Bm5kWNPh97B9Yu9pbp2u6zDA99IC4ekKD93KuzxlnLmSle4Y3dbYwk0LpMDL6lfCHKt/W7jaSIAzlsxD+QM6l7QjhWJ+kUx+UkboOISjTe7E9XmDLJR7u8LRAQylYKy4zgnv1tn/Ky09cxLKAFtgoZWQD2FAZJf9F7k1kYNwqITz3CPlLZUUn7yw3nkOOtLMI28IEv0WyYd7CMJQkS1NPJBKNOGfR/wIDAQABozowODAhBgNVHREEGjAYggpkb21haW4uY29thwQKuUvJhwR/AAABMBMGA1UdJQQMMAoGCCsGAQUFBwMBMA0GCSqGSIb3DQEBCwUAA4IBAQA8lMQJxaTey7EjXtRLSVlEAMftAQPG6jijNQuvIBQYUDauDT4W2XUZ5wAnjiOyQ83va672K1G9s8n6xlH+xwwdSNnozaKzC87vwSeZKIOdl9I5I98TGKI6OoDaezmzCwQYtHBMVQ4c7Ml8554Ft1mWSt4dMAK2rzNYjvPRLYlzp1HMnI6hkjPk4PCZwKnha0dlScati9CCt3UzXSNJOSLalKdHErH08Iqd+1BchScxCfk0xNITn1HZZGmI+vbmunok3A2lucI14rnsrcbkGYqxGikySN6B2cRLBDK4Y3wChiW6NVYtVqcx5/mZiYsGDVN+9QBd0eYUHce+77s96i3I-----END CERTIFICATE-----",
      "common_name": "www.example.com",
      "created_at": "2019-04-21T18:59:43Z",
      "description": "description for certificatehhhh",
      "domain": null,
      "enc_certificate": "",
      "enc_private_key": "",
      "expire_time": "2045-11-17T13:25:47Z",
      "fingerprint": "869df7fcb441c2ef3fb9329437815972eeb1ef0e",
      "id": "5494a835d88f40ff940554992f2f04d4",
      "name": "https_certificate",
      "private_key": "-----BEGIN PRIVATE KEY-----MIIEvgIBADANBgkqhkiG9w0BAQEFAASCBKgwggSkAgEAAoIBAQDQVAbOLe5xNf4M253Wn9vhdUzojetjv4J+B7kYwsMhRcgdcJ8KCnX1nfzTvI2ksXlTQ2o9BkpStnPetB4s32ZiJRMlk+61iUUMNsHwK2WBX57JT3JgmyVbH8GbmRY0+H3sH1i72luna7rMMD30gLh6QoP3cq7PGWcuZKV7hjd1tjCTQukwMvqV8Icq39buNpIgDOWzEP5AzqXtCOFYn6RTH5SRug4hKNN7sT1eYMslHu7wtEBDKVgrLjOCe/W2f8rLT1zEsoAW2ChlZAPYUBkl/0XuTWRg3CohPPcI+UtlRSfvLDeeQ460swjbwgS/RbJh3sIwlCRLU08kEo04Z9H/AgMBAAECggEAEIeaQqHCWZk/HyYN0Am/GJSGFa2tD60SXY2fUieh8/HlfvCArftGgMaYWPSNCJRMXB7tPwpQu19esjz4Z/cR2Je4fTLPrffGUsHFgZjv5OQBZVe4a5Hj1OcgJYhwCqPs2d9i2wToYNBbcfgh8lSETq8YaXngBO6vES9LMhHkNKKrciu9YkInNEHu6uRJ5g/eGGX3KQynTvVIhnOVGAJvjTXcoU6fm7gYdHAD6jk9lc9MEGpfYI6AdHIwFZcT/RNAxhP82lg2gUJSgAu66FfDjMwQXKbafKdP3zq4Up8a7AlekrguPtfV1vWklg+bUFhgGaiAEYTpAUN9t2DVIiijgQKBgQDnYMMsaF0r557CM1CTXUqgCZo8MKeV2jf2drlxRRwRl33SksQbzAQ/qrLdT7GP3sCGqvkxWY2FPdFYf8kxGcCeZPcIeZYCQAM41pjtsaM8tVbLWVR8UtGBuQoPSph7JNF3Tm/JH/fbwjpjP7dtJ7n8EzkRUNE6aIMHOFEeych/PQKBgQDmf1bMogx63rTcwQ0PEZ9Vt7mTgKYK4aLriWgTWHXPZxUQaYhpjXo6+lMI6DpExiDgBAkMzJGIvS7yQiYWU+wthAr9urbWYdGZlS6VjoTkF6r7VZoILXX0fbuXh6lm8K8IQRfBpJff56p9phMwaBpDNDrfpHB5utBUxs40yIdp6wKBgQC69Cp/xUwTX7GdxQzEJctYiKnBHKcspAg38zJf3bGSXU/jR4eB1lVQhELGI9CbKSdzKM71GyEImix/T7FnJSHIWlho1qVo6AQyduNWnAQD15pr8KAdXGXAZZ1FQcb3KYa+2fflERmazdOTwjYZ0tGqZnXkEeMdSLkmqlCRigWhGQKBgDak/735uP20KKqhNehZpC2dJei7OiIgRhCS/dKASUXHSW4fptBnUxACYocdDxtY4VhafI7FPMdvGl8ioYbvlHFh+X0Xs9r1S8yeWnHoXMb6eXWmYKMJrAoveLa+2cFm1Agf7nLhA4R4lqm9IpV6SKegDUkR4fxp9pPyodZPqBLLAoGBAJkD4wHW54Pwd4Ctfk9ojHjWB7pQlUYpTZO9dm+4fpCMn9Okf43AE2yAOaAP94GdzdDJkxfciXKcsYr9IIukfaoXgjKR7p1zERiWZuFF63SB4aiyX1H7IX0MwHDZQO38a5gZaOm/BUlGKMWXzuEd3fy+1rCUwzOp9LSjtJYf4ege-----END PRIVATE KEY-----",
      "project_id": "99a3fff0d03c428eac3678da6a7d0f24",
      "protection_reason": "",
      "protection_status": "nonProtection",
      "scm_certificate_id": "",
      "source": "",
      "subject_alternative_names": [
        "www.example.com"
      ],
      "type": "server",
      "updated_at": "2019-04-21T18:59:43Z"
    },
    {
      "admin_state_up": true,
      "certificate": "-----BEGIN CERTIFICATE-----MIIC4TCCAcmgAwIBAgICEREwDQYJKoZIhvcNAQELBQAwFzEVMBMGA1UEAxMMTXlDb21wYW55IENBMB4XDTE4MDcwMjEzMjU0N1oXDTQ1MTExNzEzMjU0N1owFDESMBAGA1UEAwwJbG9jYWxob3N0MIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEA0FQGzi3ucTX+DNud1p/b4XVM6I3rY7+Cfge5GMLDIUXIHXCfCgp19Z3807yNpLF5U0NqPQZKUrZz3rQeLN9mYiUTJZPutYlFDDbB8CtlgV+eyU9yYJslWx/Bm5kWNPh97B9Yu9pbp2u6zDA99IC4ekKD93KuzxlnLmSle4Y3dbYwk0LpMDL6lfCHKt/W7jaSIAzlsxD+QM6l7QjhWJ+kUx+UkboOISjTe7E9XmDLJR7u8LRAQylYKy4zgnv1tn/Ky09cxLKAFtgoZWQD2FAZJf9F7k1kYNwqITz3CPlLZUUn7yw3nkOOtLMI28IEv0WyYd7CMJQkS1NPJBKNOGfR/wIDAQABozowODAhBgNVHREEGjAYggpkb21haW4uY29thwQKuUvJhwR/AAABMBMGA1UdJQQMMAoGCCsGAQUFBwMBMA0GCSqGSIb3DQEBCwUAA4IBAQA8lMQJxaTey7EjXtRLSVlEAMftAQPG6jijNQuvIBQYUDauDT4W2XUZ5wAnjiOyQ83va672K1G9s8n6xlH+xwwdSNnozaKzC87vwSeZKIOdl9I5I98TGKI6OoDaezmzCwQYtHBMVQ4c7Ml8554Ft1mWSt4dMAK2rzNYjvPRLYlzp1HMnI6hkjPk4PCZwKnha0dlScati9CCt3UzXSNJOSLalKdHErH08Iqd+1BchScxCfk0xNITn1HZZGmI+vbmunok3A2lucI14rnsrcbkGYqxGikySN6B2cRLBDK4Y3wChiW6NVYtVqcx5/mZiYsGDVN+9QBd0eYUHce+77s96i3I-----END CERTIFICATE-----",
      "common_name": "www.example.com",
      "created_at": "2018-10-29T20:16:17Z",
      "description": "description for certificatehhhh",
      "domain": "sda.com",
      "enc_certificate": "",
      "enc_private_key": "",
      "expire_time": "2045-11-17T13:25:47Z",
      "fingerprint": "869df7fcb441c2ef3fb9329437815972eeb1ef0e",
      "id": "7875ccb4c6b44cdb90ab2ab89892ab71",
      "name": "https_certificatekkkk",
      "private_key": "-----BEGIN PRIVATE KEY-----MIIEvgIBADANBgkqhkiG9w0BAQEFAASCBKgwggSkAgEAAoIBAQDQVAbOLe5xNf4M253Wn9vhdUzojetjv4J+B7kYwsMhRcgdcJ8KCnX1nfzTvI2ksXlTQ2o9BkpStnPetB4s32ZiJRMlk+61iUUMNsHwK2WBX57JT3JgmyVbH8GbmRY0+H3sH1i72luna7rMMD30gLh6QoP3cq7PGWcuZKV7hjd1tjCTQukwMvqV8Icq39buNpIgDOWzEP5AzqXtCOFYn6RTH5SRug4hKNN7sT1eYMslHu7wtEBDKVgrLjOCe/W2f8rLT1zEsoAW2ChlZAPYUBkl/0XuTWRg3CohPPcI+UtlRSfvLDeeQ460swjbwgS/RbJh3sIwlCRLU08kEo04Z9H/AgMBAAECggEAEIeaQqHCWZk/HyYN0Am/GJSGFa2tD60SXY2fUieh8/HlfvCArftGgMaYWPSNCJRMXB7tPwpQu19esjz4Z/cR2Je4fTLPrffGUsHFgZjv5OQBZVe4a5Hj1OcgJYhwCqPs2d9i2wToYNBbcfgh8lSETq8YaXngBO6vES9LMhHkNKKrciu9YkInNEHu6uRJ5g/eGGX3KQynTvVIhnOVGAJvjTXcoU6fm7gYdHAD6jk9lc9MEGpfYI6AdHIwFZcT/RNAxhP82lg2gUJSgAu66FfDjMwQXKbafKdP3zq4Up8a7AlekrguPtfV1vWklg+bUFhgGaiAEYTpAUN9t2DVIiijgQKBgQDnYMMsaF0r557CM1CTXUqgCZo8MKeV2jf2drlxRRwRl33SksQbzAQ/qrLdT7GP3sCGqvkxWY2FPdFYf8kxGcCeZPcIeZYCQAM41pjtsaM8tVbLWVR8UtGBuQoPSph7JNF3Tm/JH/fbwjpjP7dtJ7n8EzkRUNE6aIMHOFEeych/PQKBgQDmf1bMogx63rTcwQ0PEZ9Vt7mTgKYK4aLriWgTWHXPZxUQaYhpjXo6+lMI6DpExiDgBAkMzJGIvS7yQiYWU+wthAr9urbWYdGZlS6VjoTkF6r7VZoILXX0fbuXh6lm8K8IQRfBpJff56p9phMwaBpDNDrfpHB5utBUxs40yIdp6wKBgQC69Cp/xUwTX7GdxQzEJctYiKnBHKcspAg38zJf3bGSXU/jR4eB1lVQhELGI9CbKSdzKM71GyEImix/T7FnJSHIWlho1qVo6AQyduNWnAQD15pr8KAdXGXAZZ1FQcb3KYa+2fflERmazdOTwjYZ0tGqZnXkEeMdSLkmqlCRigWhGQKBgDak/735uP20KKqhNehZpC2dJei7OiIgRhCS/dKASUXHSW4fptBnUxACYocdDxtY4VhafI7FPMdvGl8ioYbvlHFh+X0Xs9r1S8yeWnHoXMb6eXWmYKMJrAoveLa+2cFm1Agf7nLhA4R4lqm9IpV6SKegDUkR4fxp9pPyodZPqBLLAoGBAJkD4wHW54Pwd4Ctfk9ojHjWB7pQlUYpTZO9dm+4fpCMn9Okf43AE2yAOaAP94GdzdDJkxfciXKcsYr9IIukfaoXgjKR7p1zERiWZuFF63SB4aiyX1H7IX0MwHDZQO38a5gZaOm/BUlGKMWXzuEd3fy+1rCUwzOp9LSjtJYf4ege-----END PRIVATE KEY-----",
      "project_id": "99a3fff0d03c428eac3678da6a7d0f24",
      "protection_reason": "",
      "protection_status": "nonProtection",
      "scm_certificate_id": "",
      "source": "",
      "subject_alternative_names": [
        "www.example.com"
      ],
      "type": "client",
      "updated_at": "2019-04-06T21:33:24Z"
    },
    {
      "admin_state_up": true,
      "certificate": "-----BEGIN CERTIFICATE-----MIIC4TCCAcmgAwIBAgICEREwDQYJKoZIhvcNAQELBQAwFzEVMBMGA1UEAxMMTXlDb21wYW55IENBMB4XDTE4MDcwMjEzMjU0N1oXDTQ1MTExNzEzMjU0N1owFDESMBAGA1UEAwwJbG9jYWxob3N0MIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEA0FQGzi3ucTX+DNud1p/b4XVM6I3rY7+Cfge5GMLDIUXIHXCfCgp19Z3807yNpLF5U0NqPQZKUrZz3rQeLN9mYiUTJZPutYlFDDbB8CtlgV+eyU9yYJslWx/Bm5kWNPh97B9Yu9pbp2u6zDA99IC4ekKD93KuzxlnLmSle4Y3dbYwk0LpMDL6lfCHKt/W7jaSIAzlsxD+QM6l7QjhWJ+kUx+UkboOISjTe7E9XmDLJR7u8LRAQylYKy4zgnv1tn/Ky09cxLKAFtgoZWQD2FAZJf9F7k1kYNwqITz3CPlLZUUn7yw3nkOOtLMI28IEv0WyYd7CMJQkS1NPJBKNOGfR/wIDAQABozowODAhBgNVHREEGjAYggpkb21haW4uY29thwQKuUvJhwR/AAABMBMGA1UdJQQMMAoGCCsGAQUFBwMBMA0GCSqGSIb3DQEBCwUAA4IBAQA8lMQJxaTey7EjXtRLSVlEAMftAQPG6jijNQuvIBQYUDauDT4W2XUZ5wAnjiOyQ83va672K1G9s8n6xlH+xwwdSNnozaKzC87vwSeZKIOdl9I5I98TGKI6OoDaezmzCwQYtHBMVQ4c7Ml8554Ft1mWSt4dMAK2rzNYjvPRLYlzp1HMnI6hkjPk4PCZwKnha0dlScati9CCt3UzXSNJOSLalKdHErH08Iqd+1BchScxCfk0xNITn1HZZGmI+vbmunok3A2lucI14rnsrcbkGYqxGikySN6B2cRLBDK4Y3wChiW6NVYtVqcx5/mZiYsGDVN+9QBd0eYUHce+77s96i3I-----END CERTIFICATE-----",
      "common_name": "www.example.com",
      "created_at": "2019-03-31T22:23:51Z",
      "description": "",
      "domain": "sda.com",
      "enc_certificate": "",
      "enc_private_key": "",
      "expire_time": "2045-11-17T13:25:47Z",
      "fingerprint": "869df7fcb441c2ef3fb9329437815972eeb1ef0e",
      "id": "7f41c96223d34ebaa3c8e836b6625ec0",
      "name": "asdf",
      "private_key": "-----BEGIN PRIVATE KEY-----MIIEvgIBADANBgkqhkiG9w0BAQEFAASCBKgwggSkAgEAAoIBAQDQVAbOLe5xNf4M253Wn9vhdUzojetjv4J+B7kYwsMhRcgdcJ8KCnX1nfzTvI2ksXlTQ2o9BkpStnPetB4s32ZiJRMlk+61iUUMNsHwK2WBX57JT3JgmyVbH8GbmRY0+H3sH1i72luna7rMMD30gLh6QoP3cq7PGWcuZKV7hjd1tjCTQukwMvqV8Icq39buNpIgDOWzEP5AzqXtCOFYn6RTH5SRug4hKNN7sT1eYMslHu7wtEBDKVgrLjOCe/W2f8rLT1zEsoAW2ChlZAPYUBkl/0XuTWRg3CohPPcI+UtlRSfvLDeeQ460swjbwgS/RbJh3sIwlCRLU08kEo04Z9H/AgMBAAECggEAEIeaQqHCWZk/HyYN0Am/GJSGFa2tD60SXY2fUieh8/HlfvCArftGgMaYWPSNCJRMXB7tPwpQu19esjz4Z/cR2Je4fTLPrffGUsHFgZjv5OQBZVe4a5Hj1OcgJYhwCqPs2d9i2wToYNBbcfgh8lSETq8YaXngBO6vES9LMhHkNKKrciu9YkInNEHu6uRJ5g/eGGX3KQynTvVIhnOVGAJvjTXcoU6fm7gYdHAD6jk9lc9MEGpfYI6AdHIwFZcT/RNAxhP82lg2gUJSgAu66FfDjMwQXKbafKdP3zq4Up8a7AlekrguPtfV1vWklg+bUFhgGaiAEYTpAUN9t2DVIiijgQKBgQDnYMMsaF0r557CM1CTXUqgCZo8MKeV2jf2drlxRRwRl33SksQbzAQ/qrLdT7GP3sCGqvkxWY2FPdFYf8kxGcCeZPcIeZYCQAM41pjtsaM8tVbLWVR8UtGBuQoPSph7JNF3Tm/JH/fbwjpjP7dtJ7n8EzkRUNE6aIMHOFEeych/PQKBgQDmf1bMogx63rTcwQ0PEZ9Vt7mTgKYK4aLriWgTWHXPZxUQaYhpjXo6+lMI6DpExiDgBAkMzJGIvS7yQiYWU+wthAr9urbWYdGZlS6VjoTkF6r7VZoILXX0fbuXh6lm8K8IQRfBpJff56p9phMwaBpDNDrfpHB5utBUxs40yIdp6wKBgQC69Cp/xUwTX7GdxQzEJctYiKnBHKcspAg38zJf3bGSXU/jR4eB1lVQhELGI9CbKSdzKM71GyEImix/T7FnJSHIWlho1qVo6AQyduNWnAQD15pr8KAdXGXAZZ1FQcb3KYa+2fflERmazdOTwjYZ0tGqZnXkEeMdSLkmqlCRigWhGQKBgDak/735uP20KKqhNehZpC2dJei7OiIgRhCS/dKASUXHSW4fptBnUxACYocdDxtY4VhafI7FPMdvGl8ioYbvlHFh+X0Xs9r1S8yeWnHoXMb6eXWmYKMJrAoveLa+2cFm1Agf7nLhA4R4lqm9IpV6SKegDUkR4fxp9pPyodZPqBLLAoGBAJkD4wHW54Pwd4Ctfk9ojHjWB7pQlUYpTZO9dm+4fpCMn9Okf43AE2yAOaAP94GdzdDJkxfciXKcsYr9IIukfaoXgjKR7p1zERiWZuFF63SB4aiyX1H7IX0MwHDZQO38a5gZaOm/BUlGKMWXzuEd3fy+1rCUwzOp9LSjtJYf4ege-----END PRIVATE KEY-----",
      "project_id": "99a3fff0d03c428eac3678da6a7d0f24",
      "protection_reason": "",
      "protection_status": "nonProtection",
      "scm_certificate_id": "",
      "source": "",
      "subject_alternative_names": [
        "www.example.com"
      ],
      "type": "server",
      "updated_at": "2019-03-31T23:26:49Z"
    }
  ],
  "page_info": {
    "current_count": 3,
    "previous_marker": "5494a835d88f40ff940554992f2f04d4"
  },
  "request_id": "a27e7ae6-d901-4ec2-8e66-b8a1413819ad"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

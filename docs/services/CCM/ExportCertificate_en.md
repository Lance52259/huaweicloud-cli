# ExportCertificate

This API is used to export a certificate.
- International algorithm
   - When you configure the compression pattern, there are two cases: 
      - If **is_compressed** is set to **true**, a compressed file package is returned. The package name is in the format of *Certificate name*_*Lowercase letters of the type field*.**zip**, for example, **test_apache.zip**. 
       - For certificates issued with system-generated CSRs
         - If **type** is set to **APACHE**, the compressed package contains three files: **server.key** (key file in PEM format), **chain.crt** (certificate chain in PEM format), and **server.crt** (certificate in PEM format).
         - If **type** is set to **IIS**, the compressed package contains two files: **keystorePass.txt** (keystore password) and **server.pfx** (PFX certificate. The certificate and certificate chain are contained in the same file).
         - If **type** is set to **NGINX**, the compressed package contains two files: **server.key** (key file in PEM format) and **server.crt** (content in PEM format. The certificate and certificate chain are contained in the same file).
         - If **type**is set to **TOMCAT**, the compressed package contains two files: **keystorePass.txt** (keystore password) and **server.jks** (JKX certificate. The certificate and certificate chain are contained in the same file).
         - If **type** is set to **OTHER**, the compressed package contains three files: **server.key** (key file in PEM format), **chain.pem** (certificate chain), and **server.pem** (certificate). 
       - For certificates issued with an uploaded CSR:
         - If **type** is set to **APACHE**, **IIS**, or **TOMCAT**, the compressed package contains two files **chain.crt** for the certificate chain in PEM format and **server.crt** for the certificate content in PEM format.
         - If **type** is set to **NGINX**, the compressed package contains only certificate file **server.crt** in PEM format.
         - If **type** is set to **OTHER**, the compressed package contains two files **chain.pem** for the certificate chain in PEM format and **cert.pem** for the certificate content in PEM format. 
      - If **is_compressed** is set to **false**, a certificate in JSON format is returned, including the following parameters: 
        - For certificates issued with system-generated CSRs
          - If **type** is set to **APACHE**, **NGINX**, or ** OTHER**, the return parameters are as follows:
               - **certificate**: the certificate content in PEM format.
               - **certificate_chain**: the certificate chain in PEM format.
               - **private_key**: the private key of the certificate, in PEM format. If a password is set when the certificate is exported, the encrypted private key is returned.
         - If **type** is set to **IIS** or **TOMCAT**, no definition is specified currently. 
        - For certificates issued with externally imported CSRs
         - If **type** is set to **APACHE**, **NGINX**, **IIS**, **TOMCAT**, or ** OTHER**, the return parameters are as follows: 
            - **certificate**: certificate content, in PEM format
            - **certificate_chain**: certificate chain, in PEM format
- SM series cryptographic algorithms
   - When selecting whether to compress and whether to use SM series cryptographic algorithms, the options are as follows: 
      - If **is_compressed** and **is_sm_standard** are set to **true**, a compressed file package is returned. The package name is in the format of *Certificate name*_*Lowercase letters of the type field*.**zip**, for example, **test_apache.zip**. 
        - For certificates issued with system-generated CSRs
          - If **type** is set to **APACHE**", "**IIS**", "**NGINX**", or "**TOMCAT**", it is not defined currently.
          - If **type** is set to "** OTHER**", the compressed package contains six files.
                - **chain.pem**: the certificate chain in PEM format
                - **signCert.key**: the signature certificate key file in PEM format. If a password is set when the certificate is exported, the encrypted private key is returned.
                - **signCert.pem**: the signed certificate in PEM format.
                - **encSm2EnvelopedKey.key**: SM2 digital envelope file for encrypted certificates in BASE64 encoding format.(GMT-0009)
                - **signedAndEnvelopedData.key**: SM2 signature digital envelope file for encrypted certificates in BASE64 encoding format.(GMT-0010)
                - **encCert.pem**: encryption certificate in PEM format. 
        - For certificates issued with imported CSRs
          - If **type** is set to **APACHE**", "**IIS**", "**NGINX**", or "**TOMCAT**", it is not defined currently.
          - If **type** is set to "** OTHER**", the compressed package contains five files:
                 - **chain.pem**: the certificate chain in PEM format.
                 - **signCert.pem**: the signed certificate in PEM format.
                 - **encSm2EnvelopedKey.key**: SM2 digital envelope file for encrypted certificates in BASE64 encoding format.(GMT-0009)
                 - **signedAndEnvelopedData.key**: SM2 signature digital envelope file for encrypted certificates in BASE64 encoding format.(GMT-0010)
                 - **encCert.pem**: encryption certificate in PEM format. 
      - If **is_compressed** is set to **true** and **is_sm_standard** is set to **false**, a compressed file package is returned. The package name is in the format of *Certificate name*_*Lowercase letters of the type field*.**zip**, for example, **test_apache.zip**. 
        - For certificates issued with system-generated CSRs
          - If **type** is set to **APACHE**", "**IIS**", "**NGINX**", or "**TOMCAT**", it is not defined currently.
          - If **type** is set to "** OTHER**", the compressed package contains five files.
               - **chain.pem**: the certificate chain in PEM format
               - **signCert.key**: the signature certificate key file in PEM format. If a password is set when the certificate is exported, the encrypted private key is returned.
               - **signCert.pem**: the signature certificate in PEM format.
               - **encCert.key**: Private key for the encrypted certificate in PEM format. If a password is set when the certificate is exported, the encrypted private key is returned.
               - **encCert.pem**: encrypted certificate in PEM format. 
        - For certificates issued with uploaded CSRs
           - If **type** is set to **APACHE**", "**IIS**", "**NGINX**", or "**TOMCAT**", it is not defined currently.
           - If **type** is set to "** OTHER**", the compressed package contains four files:
               - **chain.pem**: the certificate chain in PEM format.
               - **signCert.pem**: the signature certificate in PEM format.
               - **encCert.key**: Private key for the encryption certificate in PEM format.
               - **encCert.pem**: encryption certificate in PEM format. 
      - If **is_compressed** is set to **false** and **is_sm_standard** is set to **true**, a certificate in JSON format is returned, including the following parameters: 
        - For certificates issued with system-generated CSRs
           - If **type** is set to **APACHE**, **IIS*, **NGINX**, or **TOMCAT**, it is not defined currently.
           - If **type** is set to ** **OTHER**, the following parameters are returned:
               - **certificate_chain**: the certificate chain in PEM format.
               - **certificate**: the signature certificate content in PEM format.
               - **private_key**: the private key of the certificate, in PEM format. If a password is set when the certificate is exported, the encrypted private key is returned.
               - **enc_certificate**: Encryption certificate content in PEM format.
               - **enc_sm2_enveloped_key**: SM2 digital envelope file for encrypted certificates in BASE64 encoding format.(GMT-0009)
               - **signed_and_enveloped_data**: SM2 signature digital envelope file for encrypted certificates in BASE64 encoding format.(GMT-0010)
        - For certificates issued with imported CSRs
           - If **type** is set to **APACHE**, **IIS*, **NGINX**, or **TOMCAT**, it is not defined currently.
           - If **type** is set to ** **OTHER**, the following parameters are returned: 
               - **certificate_chain**: the certificate chain in PEM format.
               - **certificate**: the signature certificate content in PEM format.
               - **enc_certificate**: Encryption certificate content in PEM format.
               - **enc_sm2_enveloped_key**: SM2 digital envelope file for encrypted certificates in BASE64 encoding format.(GMT-0009)
               - **signed_and_enveloped_data**: SM2 signature digital envelope file for encrypted certificates in BASE64 encoding format.(GMT-0010)
      - If **is_compressed** is set to **false** and **is_sm_standard** is set to **false**, a certificate in JSON format is returned, including the following parameters: 
        - For certificates issued with system-generated CSRs
           - If **type** is set to **APACHE**, **IIS*, **NGINX**, or **TOMCAT**, it is not defined currently.
           - If **type** is set to ** **OTHER**, the following parameters are returned: 
               - **certificate_chain**: the certificate chain in PEM format.
               - **certificate**: the signature certificate content in PEM format.
               - **private_key**: the private key of the certificate, in PEM format. If a password is set when the certificate is exported, the encrypted private key is returned.
               - **enc_certificate**: Encryption certificate content in PEM format.
               - **enc_private_key**: Private key of the encryption certificate in PEM format. If a password is set when the certificate is exported, the encrypted private key is returned. 
        - For certificates issued with imported CSRs
           - If **type** is set to **APACHE**, **IIS*, **NGINX**, or **TOMCAT**, it is not defined currently.
           - If **type** is set to ** **OTHER**, the following parameters are returned:
                 - **certificate_chain**: the certificate chain in PEM format.
                 - **certificate**: the signature certificate content in PEM format.
                 - **enc_certificate**: Encryption certificate content in PEM format.
                 - **enc_private_key**: Private key of the encryption certificate in PEM format. 
> Only certificates in the **Issued** status can be exported.

- Service: CCM (CCM)
- API Version: v1
- Request: `POST /v1/private-certificates/{{certificate_id}}/export`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --certificate_id
    required    string    path    ID of the private certificate you want to export.
  --is_compressed
    required    string    body    Whether to compress. 
      - **true**
     - **false**
  --type
    required    string    body    Type of the server on which the certificate is installed. The options are as follows: 
      - **APACHE**: This parameter is recommended for Apache servers.
      - **NGINX**: This parameter is recommended for Nginx servers. - **IIS**: This parameter is recommended for Windows servers. - **TOMCAT**: This parameter is recommended for Tomcat servers.
      - ** OTHER**: This parameter is recommended when you expect to download a certificate in PEM format.
  --is_sm_standard
    optional    string    body    Whether a SM series cryptographic algorithm in GMT-0009 and GMT-0010 standard is used. This parameter is valid only when SM2 cryptographic algorithm is used. If this parameter is not specified, the default value **false** is used. 
      - **true**
      - **false**
  --password
    optional    string    body    The password used to encrypt private keys. It can contain letters, digits, and some special characters (,.+-_#.). It can contain a maximum of 32 characters. If you do not specify it, private keys will not be encrypted when you export them.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CCM ExportCertificate --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CCM ExportCertificate --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "is_compressed": "string",
    "is_sm_standard": "string",
    "password": "string",
    "type": "string"
  },
  "path": {
    "certificate_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CCM ExportCertificate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  private_key
    string    Private key content.
  certificate
    string    Certificate content.
  certificate_chain
    string    Certificate chain content.
  enc_certificate
    string    Encryption certificate content.
  enc_private_key
    string    Private key of the encryption certificate.
  enc_sm2_enveloped_key
    string    GMT-0009 SM2 digital envelope for encrypting private keys.
  signed_and_enveloped_data
    string    GMT-0010 SM2 signature digital envelope for encrypting private keys.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "certificate": "-----BEGIN CERTIFICATE-----\r\n******\r\n-----END CERTIFICATE-----",
  "certificate_chain": "-----BEGIN CERTIFICATE-----\r\n******\r\n-----END CERTIFICATE-----\r\n-----BEGIN CERTIFICATE-----\r\n******\r\n-----END CERTIFICATE-----",
  "private_key": "-----BEGIN RSA PRIVATE KEY-----\r\n******\r\n-----END RSA PRIVATE KEY-----\r\n"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "PCA.XXX",
  "error_msg": "XXX"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "PCA.XXX",
  "error_msg": "XXX"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "PCA.XXX",
  "error_msg": "XXX"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "PCA.XXX",
  "error_msg": "XXX"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "PCA.XXX",
  "error_msg": "XXX"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

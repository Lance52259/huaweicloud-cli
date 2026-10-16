# ExportCertificate

This API is used to export a certificate.

- Service: SCM (SCM)
- API Version: v3
- Request: `POST /v3/scm/certificates/{{certificate_id}}/export`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --certificate_id
    required    string    path    Certificate ID.
```

## Examples

```bash
hcloud SCM ExportCertificate --cli-profile=profileName --certificate_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  entire_certificate
    string    Certificate and certificate chain.
  certificate
    string    Certificate content, excluding the certificate chain.
  certificate_chain
    string    Certificate chain
  private_key
    string    Private key of a certificate
  enc_certificate
    string    Encryption certificate content
  enc_private_key
    string    Encryption certificate private key.
    - Method of self-generating CSR files: This field is encrypted and needs to be decrypted.
    The decryption process is as follows:
    1. Obtain the symmetric key ciphertext and encrypted private key ciphertext from digital envelope.
    2. Use the signature private key to decrypt the symmetric key ciphertext to obtain the symmetric key plaintext.
    3. Use the symmetric key to decrypt the encrypted private key ciphertext to obtain the encrypted private key plaintext.
    - Method of Non-self-generated CSR files: This field does not need to be decrypted.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "certificate": "-----BEGIN CERTIFICATE-----*******-----END CERTIFICATE-----",
  "certificate_chain": "-----BEGIN CERTIFICATE-----*******-----END CERTIFICATE-----",
  "entire_certificate": "-----BEGIN CERTIFICATE---******----END CERTIFICATE----------BEGIN CERTIFICATE---******----END CERTIFICATE-----",
  "private_key": "-----BEGIN RSA PRIVATE KEY-----******-----END RSA PRIVATE KEY-----"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "SCM.XXX",
  "error_msg": "XXX"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "SCM.XXX",
  "error_msg": "XXX"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "SCM.XXX",
  "error_msg": "XXX"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

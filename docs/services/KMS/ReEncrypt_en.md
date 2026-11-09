# ReEncrypt

Decrypt the ciphertext using the source key and then use a specified key for encryption.
Re-encrypt the DEK ciphertext encrypted with CreateDatekey, CreateDatakeyWithoutPlainText, and EncryptDatakey into new DEK ciphertext.
Re-encrypt the ciphertext encrypted with EncryptData into new ciphertext.

- Service: KMS (KMS)
- API Version: v2
- Request: `POST /v1.0/{{project_id}}/kms/re-encrypt`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cipher_text
    required    string    body    Ciphertext to be re-encrypted
  --destination_key_id
    required    string    body    Target key ID, which is used to encrypt the decrypted plaintext.
  --datakey_cipher_length
    optional    string    body    If the ciphertext is a DEK encrypted in CBC mode, specify this parameter, which indicates the byte length of plaintext key material.
  --destination_additional_authenticated_data
    optional    string    body    If this parameter is specified, it will be used as AAD during re-encryption.
  --destination_encryption_algorithm
    optional    string    body    Encryption algorithm used for new ciphertext re-encryption. The default value is SYMMETRIC_DEFAULT. Possible values are as follows:
    SYMMETRIC_DEFAULT
    RSAES_OAEP_SHA_1
    RSAES_OAEP_SHA_256
    SM2_ENCRYPT
    Note: RSAES_OAEP_SHA_1 is no longer secure. Exercise caution.
  --source_additional_authenticated_data
    optional    string    body    Additional authenticated data (AAD) used during original ciphertext encryption. If AAD is not specified during encryption, do not configure this parameter. Otherwise, the decryption fails.
  --source_encryption_algorithm
    optional    string    body    Encryption algorithm used for original ciphertext encryption. The default value is SYMMETRIC_DEFAULT. Possible values are as follows:
    SYMMETRIC_DEFAULT
    RSAES_OAEP_SHA_1
    RSAES_OAEP_SHA_256
    SM2_ENCRYPT
    Note: RSAES_OAEP_SHA_1 is no longer secure. Exercise caution.
  --source_key_id
    optional    string    body    Original key ID, which is used to decrypt the ciphertext. For ciphertext encrypted using an asymmetric key, this parameter is mandatory. For ciphertext encrypted using a symmetric key, this parameter is optional (recommennded). KMS will use the configured source_key_id for decryption. If this parameter is not specified, KMS will attempt to extract the key ID used for encryption from the ciphertext and use it for decryption.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud KMS ReEncrypt --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud KMS ReEncrypt --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "cipher_text": "string",
    "datakey_cipher_length": "string",
    "destination_additional_authenticated_data": "string",
    "destination_encryption_algorithm": "string",
    "destination_key_id": "string",
    "source_additional_authenticated_data": "string",
    "source_encryption_algorithm": "string",
    "source_key_id": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud KMS ReEncrypt --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  key_id
    string    Key ID used during re-encryption
  source_key_id
    string    Key ID used for original ciphertext encryption
  source_encryption_algorithm
    string    Encryption algorithm used for original ciphertext encryption
  destination_encryption_algorithm
    string    Encryption algorithm used for re-encryption
  cipher_text
    string    Re-encrypted ciphertext
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "cipher_text": "string",
  "destination_encryption_algorithm": "string",
  "key_id": "string",
  "source_encryption_algorithm": "string",
  "source_key_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

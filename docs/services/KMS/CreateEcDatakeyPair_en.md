# CreateEcDatakeyPair

- Function: When you create a data key pair, there are plaintext public key and ciphertext private key in the output. Whether the plaintext private key is returned is determined on the parameter.

- Service: KMS (KMS)
- API Version: v2
- Request: `POST /v1.0/{{project_id}}/kms/create-ec-datakey-pair`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --key_id
    required    string    body    A 36-byte key ID which matches the regular expression ^[0-9a-z]{8}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{12}$.
     Example: 0d0466b0-e727-4d9c-b35d-f84bb474a37f。
  --key_spec
    required    string    body    The algorithm, length, and curve information need to be included. Possible values include ECC_NIST_P256, ECC_NIST_P384, ECC_NIST_P521, ECC_SECG_P256K1, SM2
  --additional_authenticated_data
    optional    string    body    Additional information of authentication and encryption. Do not enter sensitive information.
  --pin
    optional    string    body    PIN code, which is used to authenticate the data key. This parameter is valid only in the level-4 cryptography testing scenario.
  --pin_type
    optional    string    body    PIN code type. The default value is **CipherText**. The value can be:
    - **PlainText**: plaintext PIN
    - **CipherText**: ciphertext PIN
  --sequence
    optional    string    body    A 36-byte serial number of a request message.
    For example, 919c82d4-8046-4722-9094-35c3c6524cff.
  --with_plain_text
    optional    boolean    body    Whether to return the plaintext private key. The default value is true.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud KMS CreateEcDatakeyPair --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud KMS CreateEcDatakeyPair --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "additional_authenticated_data": "string",
    "key_id": "string",
    "key_spec": "ECC_NIST_P256",
    "pin": "string",
    "pin_type": "CipherText",
    "sequence": "string",
    "with_plain_text": true
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud KMS CreateEcDatakeyPair --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  key_id
    string    Key ID.
  key_spec
    string    The algorithm, length, and curve information need to be included. Possible values include RSA_2048, RSA_3072, RSA_4096, and ECC_NIST_P256. | ECC_NIST_P384 | ECC_NIST_P521 | ECC_SECG_P256K1 | SM2
  public_key
    string    Plaintext public key information
  private_key_cipher_text
    string    Ciphertext private key
  private_key_plain_text
    string    Plaintext private key. There can only be one value for private_key_plain_text, wrapped_private_key, and ciphertext_recipient.
  wrapped_private_key
    string    Ciphertext private key encrypted by a custom private key. There can only be one value for private_key_plain_text, wrapped_private_key, and ciphertext_recipient.
  ciphertext_recipient
    string    Ciphertext private key encrypted by a QingTian public key. There can only be one value for private_key_plain_text, wrapped_private_key, and ciphertext_recipient.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "ciphertext_recipient": "ciphertext_recipient",
  "key_id": "0d0466b0-e727-4d9c-b35d-f84bb474a37f",
  "key_spec": "ECC_NIST_P256",
  "private_key_cipher_text": "private_key_cipher_text",
  "private_key_plain_text": "private_key_plain_text",
  "public_key": "public_key",
  "wrapped_private_key": "wrapped_private_key"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

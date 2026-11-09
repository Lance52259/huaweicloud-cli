# EncryptDatakey

- Description: This API is used to encrypt a DEK by using a specified CMK.

- Service: KMS (KMS)
- API Version: v2
- Request: `POST /v1.0/{{project_id}}/kms/encrypt-datakey`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --datakey_plain_length
    required    string    body    Number of bytes of a DEK in plaintext. The value range is 1 to 1024.
    Number of bytes of a DEK in plaintext. The value is **64**.
  --key_id
    required    string    body    Key ID. It should be 36 bytes and match the regular expression **^[0-9a-z]{8}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{12}$**.
    Example: 0d0466b0-e727-4d9c-b35d-f84bb474a37f
  --plain_text
    required    string    body    If a CMK uses AES, the DEK plaintext and its SHA256 value (32 bytes) are hexadecimal strings.
  --additional_authenticated_data
    optional    string    body    Additional information of authentication and encryption. Do not enter sensitive information.
  --key_spec
    optional    string    body    The algorithm of data key to be encrypted. Possible values include SM2, RSA. This parameter is valid only in the level-4 cryptography testing scenario.
  --pin
    optional    string    body    PIN code, which is used to authenticate the data key. This parameter is valid only in the level-4 cryptography testing scenario.
  --pin_type
    optional    string    body    PIN code type. The default value is **CipherText**. The value can be:
    - **PlainText**: plaintext PIN
    - **CipherText**: ciphertext PIN
  --sequence
    optional    string    body    36-byte sequence number of a request message.
    Example: 919c82d4-8046-4722-9094-35c3c6524cff
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud KMS EncryptDatakey --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud KMS EncryptDatakey --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "additional_authenticated_data": "string",
    "datakey_plain_length": "string",
    "key_id": "string",
    "key_spec": "SM2",
    "pin": "string",
    "pin_type": "CipherText",
    "plain_text": "string",
    "sequence": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud KMS EncryptDatakey --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  key_id
    string    Key ID
  cipher_text
    string    Ciphertext DEK in hexadecimal format. Two characters represent 1 byte.
  datakey_length
    string    Length of a DEK, in bytes.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "cipher_text": "020098009EEAFCE122CAA5927D2XXX...",
  "datakey_length": "64",
  "key_id": "0d0466b0-e727-4d9c-b35d-f84bb474a37f"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

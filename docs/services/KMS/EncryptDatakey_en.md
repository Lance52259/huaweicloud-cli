# EncryptDatakey

- Description: This API is used to encrypt a DEK by using a specified CMK.

- Service: KMS (KMS)
- API Version: v2
- Request: `POST /v1.0/{{project_id}}/kms/encrypt-datakey`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud KMS EncryptDatakey --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud KMS EncryptDatakey --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "additional_authenticated_data": "value",
    "datakey_plain_length": "value",
    "key_id": "value",
    "key_spec": "value",
    "pin": "value",
    "pin_type": "value",
    "plain_text": "value",
    "sequence": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud KMS EncryptDatakey --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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

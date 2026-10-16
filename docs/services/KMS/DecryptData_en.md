# DecryptData

- Description:This API is used to decrypt data.

- Service: KMS (KMS)
- API Version: v2
- Request: `POST /v1.0/{{project_id}}/kms/decrypt-data`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cipher_text
    required    string    body    Ciphertext of encrypted data. Its is the value of **cipher_text** in the data encryption result and matches the regular expression **^[0-9a-zA-Z+/=]{188,5648}$**.
  --additional_authenticated_data
    optional    string    body    Additional information of authentication and encryption. Do not enter sensitive information.
  --encryption_algorithm
    optional    string    body    Data encryption algorithm. This parameter must be specified if an asymmetric key is used. The default value is **SYMMETRIC_DEFAULT**. Valid values are as follows:
     - SYMMETRIC_DEFAULT
     - RSAES_OAEP_SHA_256
  --key_id
    optional    string    body    36-byte ID of a CMK that matches the regular expression **^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$**. This parameter must be specified if the ciphertext is encrypted using an asymmetric key.
    Example: 0d0466b0-e727-4d9c-b35d-f84bb474a37f
  --sequence
    optional    string    body    36-byte sequence number of a request message.
    Example: 919c82d4-8046-4722-9094-35c3c6524cff
```

## Examples

1. Run `hcloud KMS DecryptData --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud KMS DecryptData --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "additional_authenticated_data": "value",
    "cipher_text": "value",
    "encryption_algorithm": "value",
    "key_id": "value",
    "sequence": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud KMS DecryptData --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  key_id
    string    Key ID.
  plain_text
    string    Plaintext.
  plain_text_base64
    string    Base64 value in plaintext. In asymmetric encryption, if the encrypted plaintext contains invisible characters, the Base64 value will be used as the decryption result.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "key_id": "bb6a3d22-dc93-47ac-b5bd-88df7ad35f1e",
  "plain_text": "hello world",
  "plain_text_base64": "aGVsbG8gd29ybGQ="
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# DecryptDatakey

- Description: This API is used to decrypt a DEK by using a specified CMK.

- Service: KMS (KMS)
- API Version: v2
- Request: `POST /v1.0/{{project_id}}/kms/decrypt-datakey`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cipher_text
    required    string    body    Hexadecimal string of the DEK ciphertext and the metadata. It is the value of **cipher_text** in the encryption result.
  --datakey_cipher_length
    required    string    body    Number of bytes of a key. The value range is 1 to 1024.
    Number of bytes of a key. The value is **64**.
  --key_id
    required    string    body    Key ID. It should be 36 bytes and match the regular expression ^[0-9a-z]{8}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{12}$.
    Example: 0d0466b0-e727-4d9c-b35d-f84bb474a37f
  --additional_authenticated_data
    optional    string    body    Additional information of authentication and encryption. Do not enter sensitive information.
  --sequence
    optional    string    body    36-byte sequence number of a request message.
    Example: **919c82d4-8046-4722-9094-35c3c6524cff**
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud KMS DecryptDatakey --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud KMS DecryptDatakey --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "additional_authenticated_data": "string",
    "cipher_text": "string",
    "datakey_cipher_length": "string",
    "key_id": "string",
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
hcloud KMS DecryptDatakey --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data_key
    string    Hexadecimal string of the plaintext of a DEK
  datakey_length
    string    Length of a plaintext DEK, in bytes.
  datakey_dgst
    string    Hexadecimal string corresponding to the SHA-256 hash value of the plaintext of a DEK.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_key": "000000e724d9cb35df84bb474a37fXXX...",
  "datakey_dgst": "F5A5FD42D16A20302798EF6ED3099XXX...",
  "datakey_length": "64"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

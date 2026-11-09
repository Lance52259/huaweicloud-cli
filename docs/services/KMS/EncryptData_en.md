# EncryptData

- Description: This API is used to encrypt data by using a specified CMK.

- Service: KMS (KMS)
- API Version: v2
- Request: `POST /v1.0/{{project_id}}/kms/encrypt-data`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --key_id
    required    string    body    Key ID. It should be 36 bytes and match the regular expression **^[0-9a-z]{8}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{12}$**.
    Example: 0d0466b0-e727-4d9c-b35d-f84bb474a37f
  --plain_text
    required    string    body    Plaintext data. It can be 1 to 4,096 bytes and should match the regular expression **^.{1,4096}$**. After it is converted to a byte array, its length should still be 1 to 4096 bytes.
  --additional_authenticated_data
    optional    string    body    Additional information of authentication and encryption. Do not enter sensitive information.
  --encryption_algorithm
    optional    string    body    Data encryption algorithm. This parameter must be specified if an asymmetric key is used. The default value is **SYMMETRIC_DEFAULT**. Valid values are as follows:
     - SYMMETRIC_DEFAULT
     - RSAES_OAEP_SHA_256
  --sequence
    optional    string    body    36-byte sequence number of a request message.
    Example: 919c82d4-8046-4722-9094-35c3c6524cff
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud KMS EncryptData --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud KMS EncryptData --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "additional_authenticated_data": "string",
    "encryption_algorithm": "SYMMETRIC_DEFAULT",
    "key_id": "string",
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
hcloud KMS EncryptData --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  key_id
    string    Key ID.
  cipher_text
    string    Ciphertext DEK in hexadecimal format. Two characters represent 1 byte.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "cipher_text": "AgDoAG7EsEc2OHpQxz4gDFDH54CqwaelpTdEl+RFXXX...",
  "key_id": "bb6a3d22-dc93-47ac-b5bd-88df7ad35f1e"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

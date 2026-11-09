# ValidateSignature

- Description: This API uses the private key of an asymmetric key to verify a signature.

- Service: KMS (KMS)
- API Version: v2
- Request: `POST /v1.0/{{project_id}}/kms/verify`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --key_id
    required    string    body    36-byte ID of a CMK that matches the regular expression **^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$**.
    Example: 0d0466b0-e727-4d9c-b35d-f84bb474a37f
  --message
    required    string    body    Message digest or message to be signed. The message must use the Base64 encoding and be less than 4096 bytes.
  --signature
    required    string    body    Signature value to be verified, which is encoded using Base64.
  --signing_algorithm
    required    string    body    Signature algorithm. Its value can be:
     - RSASSA_PSS_SHA_256
     - RSASSA_PSS_SHA_384
     - RSASSA_PSS_SHA_512
     - RSASSA_PKCS1_V1_5_SHA_256
     - RSASSA_PKCS1_V1_5_SHA_384
     - RSASSA_PKCS1_V1_5_SHA_512
     - ECDSA_SHA_256
     - ECDSA_SHA_384
     - ECDSA_SHA_512
     - ED25519_SHA_512
     - ED25519_PH_SHA_512
  --message_type
    optional    string    body    Message type. The default value is **DIGEST**. Its value can be:
     - DIGEST (message digest)
     - RAW (original message)
  --sequence
    optional    string    body    36-byte sequence number of a request message.
    Example: 919c82d4-8046-4722-9094-35c3c6524cff
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud KMS ValidateSignature --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud KMS ValidateSignature --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "key_id": "string",
    "message": "string",
    "message_type": "DIGEST",
    "sequence": "string",
    "signature": "string",
    "signing_algorithm": "RSASSA_PSS_SHA_256"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud KMS ValidateSignature --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  key_id
    string    Key ID.
  signature_valid
    string    Whether the signature is valid. Its value can be **true** (valid) or **false** (invalid).
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "key_id": "0d0466b0-e727-4d9c-b35d-f84bb474a37f",
  "signature_valid": "true"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

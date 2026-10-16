# ValidateSignature

- Description: This API uses the private key of an asymmetric key to verify a signature.

- Service: KMS (KMS)
- API Version: v2
- Request: `POST /v1.0/{{project_id}}/kms/verify`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud KMS ValidateSignature --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud KMS ValidateSignature --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "key_id": "value",
    "message": "value",
    "message_type": "value",
    "sequence": "value",
    "signature": "value",
    "signing_algorithm": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud KMS ValidateSignature --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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

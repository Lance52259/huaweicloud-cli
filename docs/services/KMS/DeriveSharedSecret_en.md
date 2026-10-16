# DeriveSharedSecret

- Function: Derive a shared key.

- Service: KMS (KMS)
- API Version: v2
- Request: `POST /v1.0/{{project_id}}/kms/derive-shared-secret`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --key_agreement_algorithm
    required    string    body    Key negotiation algorithm. Only ECDH is supported.
  --key_id
    required    string    body    Key ID
  --public_key
    required    string    body    Public key of the key pair on the peer end. Ensure that it is the public key of an EC_P256, EC_384, SECP256K1, or SM2 (supported only in China)key pair. The public key must be a Base64 string of the DER-encoded X.509 type.
  --recipient.attestation_document
    optional    string    body    Proof document of QingTian confidential computing
  --recipient.key_encryption_algorithm
    optional    string    body    Specify an encryption algorithm. Only RSAES_OAEP_SHA_256 is supported.
```

## Examples

1. Run `hcloud KMS DeriveSharedSecret --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud KMS DeriveSharedSecret --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "key_agreement_algorithm": "value",
    "key_id": "value",
    "public_key": "value",
    "recipient": {
      "attestation_document": "value",
      "key_encryption_algorithm": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud KMS DeriveSharedSecret --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  key_id
    string    Key ID
  key_agreement_algorithm
    string    Key negotiation algorithm
  shared_secret
    string    The key negotiated by the KMS private key and the public key on the peer end, in Base64 format. If the response body contains ciphertext_recipient, shared_secret is not contained.
  ciphertext_recipient
    string    The ciphertext generated after encrypting the key negotiated by the KMS private key and your peer public key using the QingTian proof document. The ciphertext can be decrypted using only the private key in the confidential environment. The system responds ciphertext_recipient only after a QingTian proof document is specified. Otherwise, the system responds shared_secret to provide the shared key plaintext.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "key_agreement_algorithm": "ECDH",
  "key_id": "f1b8b45f-9f87-43e2-b00c-8a4ca6eb1e39",
  "shared_secret": "9ZV21q1r/zKBEibefcb0BgssKTwK0wTTstze45vZ358="
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

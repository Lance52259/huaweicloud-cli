# DecryptDatakeyCapsule

This API is used to decrypt a key capsule.

- Service: KMS (KMS)
- API Version: v2
- Request: `POST /v1.0/{{project_id}}/kms/datakey-capsule/decrypt`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --datakey_capsule
    required    string    body    **Definition**
    Key capsule
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --key_id
    required    string    body    **Definition**
    Key ID
    **Constraints**
    The value is in UUID format and must match the regular expression **^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$**.
    **Range**
    N/A
    **Default Value**
    N/A
  --attestation_document.custom_public_key
    optional    string    body    **Definition**
    Public key information of a general access point
    **Constraints**
    The value is a Base64 string in the X509 public key format.
    **Range**
    N/A
    **Default Value**
    N/A
  --attestation_document.custom_signature
    optional    string    body    **Definition**
    Signature information of a general access point
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --attestation_document.ecs_signature
    optional    string    body    **Definition**
    ECS attestation document
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --attestation_document.expire_time
    optional    string    body    **Definition**
    Expiration time of the general signature information
    **Constraints**
    The time is in ISO 8601 format: yyyy-mm-ddTHH:MM:SSZ.
    **Range**
    N/A
    **Default Value**
    N/A
  --attestation_document.service_token
    optional    string    body    **Definition**
    CCE access credential
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --public_key
    optional    string    body    **Definition**
    Public key information, which is encrypted using the RSAES_OAEP_SHA_256 algorithm. If **public_key** is specified, KMS uses the public key to encrypt the plaintext DEK and returns the encrypted DEK.
    **Constraints**
    Only RSA public keys are supported.
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. Run `hcloud KMS DecryptDatakeyCapsule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud KMS DecryptDatakeyCapsule --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "attestation_document": {
      "custom_public_key": "value",
      "custom_signature": "value",
      "ecs_signature": "value",
      "expire_time": "value",
      "service_token": "value"
    },
    "datakey_capsule": "value",
    "key_id": "value",
    "public_key": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud KMS DecryptDatakeyCapsule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  key_id
    string    **Definition**
    Key ID
    **Range**
    N/A
  instance_id
    string    **Definition**
    ID of the instance where the decryption capsule is located
    **Range**
    The value is the ECS ID, CCE cluster ID, or the value of **access_point_id** in common scenarios.
  datakey
    string    **Definition**
    Either **datakey** or **datakey_cipher** is returned. If **public_key** is not specified, **datakey** is returned.
    **Range**
    N/A
  datakey_cipher
    string    **Definition**
    Either **datakey** or **datakey_cipher** is returned. If **public_key** is specified, after **datakey** is encrypted using **public_key**, **datakey_cipher** is returned.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "datakey": "string",
  "datakey_cipher": "string",
  "instance_id": "string",
  "key_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

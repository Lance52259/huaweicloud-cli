# ImportPrivateKey

Import the private key to the specified key pair.

- Service: KPS (KPS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/keypairs/private-key/import`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --keypair.key_protection.encryption.type
    required    string    body    Value options:
              - default: The default encryption mode. Applicable to sites where KMS is not deployed.
              - kms: KMS encryption mode.
    If the KMS service is not available at the site, set this parameter to default.
  --keypair.key_protection.private_key
    required    string    body    Import the private key of the SSH key pair.
  --keypair.name
    required    string    body    Specifies the name of the SSH key pair. - The name of the new key pair cannot be the same as the name of an existing key pair. - The SSH key pair name consists of letters, digits, underscores (_), and hyphens (-). The length cannot exceed 64 bytes.
  --keypair.key_protection.encryption.kms_key_id
    optional    string    body    ID of a KMS key.
    - If type is set to kms, you must set "kms_key_name" or "kms_key_id".
  --keypair.key_protection.encryption.kms_key_name
    optional    string    body    Name of a KMS key.
    - If type is set to kms, you must set "kms_key_name" or "kms_key_id".
  --keypair.user_id
    optional    string    body    Information about the user to which the SSH key pair belongs
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud KPS ImportPrivateKey --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud KPS ImportPrivateKey --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "keypair": {
      "key_protection": {
        "encryption": {
          "kms_key_id": "string",
          "kms_key_name": "string",
          "type": "default"
        },
        "private_key": "string"
      },
      "name": "string",
      "user_id": "string"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud KPS ImportPrivateKey --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  keypair.name
    string    Indicates the name of the SSH key pair. - The name of a new key pair cannot be the same as that of an existing key pair. - The SSH key pair name consists of letters, digits, underscores (_), and hyphens (-). The length cannot exceed 64 bytes.
  keypair.user_id
    string    Information about the user to which the SSH key pair belongs
  keypair.key_protection.private_key
    string    Private key of the imported SSH key pair.
  keypair.key_protection.encryption.type
    string    Value options:
              - default: The default encryption mode. Applicable to sites where KMS is not deployed.
              - kms: KMS encryption mode.
    If the KMS service is not available at the site, set this parameter to default.
  keypair.key_protection.encryption.kms_key_name
    string    Name of a KMS key.
    - If type is set to kms, you must set "kms_key_name" or "kms_key_id".
  keypair.key_protection.encryption.kms_key_id
    string    ID of a KMS key.
    - If type is set to kms, you must set "kms_key_name" or "kms_key_id".
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "keypair": {
    "name": "demo2"
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "KPS.XXX",
  "error_msg": "XXX"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

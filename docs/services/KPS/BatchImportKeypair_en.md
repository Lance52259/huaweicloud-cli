# BatchImportKeypair

Import SSH key pairs in batches. A maximum of 10 SSH key pairs can be imported at a time.

- Service: KPS (KPS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/keypairs/batch-import`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --[N].keypair.key_protection.encryption.kms_key_id
    optional    string    body    ID of a KMS key.
    - If type is set to kms, you must set "kms_key_name" or "kms_key_id".
  --[N].keypair.key_protection.encryption.kms_key_name
    optional    string    body    Name of a KMS key.
    - If type is set to kms, you must set "kms_key_name" or "kms_key_id".
  --[N].keypair.key_protection.encryption.type
    optional    string    body    Value options:
              - default: The default encryption mode. Applicable to sites where KMS is not deployed.
              - kms: KMS encryption mode.
    If the KMS service is not available at the site, set this parameter to default.
  --[N].keypair.key_protection.private_key
    optional    string    body    Private key of the imported SSH key pair.
  --[N].keypair.name
    optional    string    body    Name of an SSH key pair
             - The name of a key pair must be unique.
    - The key pair name can contain letters, digits, underscores (_), and hyphens (-) and cannot exceed 255 bytes.
  --[N].keypair.public_key
    optional    string    body    String of an imported public key
  --[N].keypair.scope
    optional    string    body    Tenant-level or user-level. domain or user.
  --[N].keypair.type
    optional    string    body    SSH key pair type. ssh or x509.
  --[N].keypair.user_id
    optional    string    body    User that an SSH key pair belongs to
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud KPS BatchImportKeypair --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud KPS BatchImportKeypair --skeleton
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
      "public_key": "string",
      "scope": "domain",
      "type": "ssh",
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
hcloud KPS BatchImportKeypair --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  failed_keypairs.[N].keypair_name
    string    SSH key pair name.
  failed_keypairs.[N].failed_reason
    string    Cause of import failure.
  succeeded_keypairs.[N].keypair.name
    string    SSH key pair name
  succeeded_keypairs.[N].keypair.type
    string    SSH key pair type. ssh or x509.
  succeeded_keypairs.[N].keypair.public_key
    string    Public key information about an SSH key pair
  succeeded_keypairs.[N].keypair.private_key
    string    Private key information about an SSH key pair.
             - When an SSH key pair is created, the response contains private_key information.
             - When an SSH key pair is imported, the response does not contain private_key information.
  succeeded_keypairs.[N].keypair.fingerprint
    string    Fingerprint information about an SSH key pair
  succeeded_keypairs.[N].keypair.user_id
    string    User that an SSH key pair belongs to
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "failed_keypairs": [
    {
      "failed_reason": "{\"error_code\":\"KPS.7004\", \"error_msg\":\"Key pair 'demo3' already exists.\"}",
      "keypair_name": "demo3"
    }
  ],
  "succeeded_keypairs": [
    {
      "keypair": {
        "fingerprint": "SHA256:Wm91+h496cPk5JleSp4RdD2n4Z/5KdlDeD51lmiZ11M",
        "name": "demo2",
        "public_key": "ssh-rsa AAAAB3NzaC1yc2EAAAADAQABAAAA... Generated-by-Nova\n",
        "type": "ssh",
        "user_id": "6c2a33b1b8474d0dbac0a24297127525"
      }
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

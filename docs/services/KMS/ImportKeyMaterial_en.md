# ImportKeyMaterial

- Description: This API is used to import key materials.

- Service: KMS (KMS)
- API Version: v2
- Request: `POST /v1.0/{{project_id}}/kms/import-key-material`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --encrypted_key_material
    required    string    body    Encrypted symmetric key material, which is in Base64 format and matches the regular expression **^[0-9a-zA-Z+/=]{344,360}$**. If an asymmetric key is imported, this parameter is a temporary intermediate key used to encrypt the private key.
  --import_token
    required    string    body    Key import token in Base64 format, which matches the regular expression **^[0-9a-zA-Z+/=]{200,6144}$**.
  --key_id
    required    string    body    Key ID. It should be 36 bytes and match the regular expression **^[0-9a-z]{8}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{12}$**.
    Example: 0d0466b0-e727-4d9c-b35d-f84bb474a37f
  --encrypted_privatekey
    optional    string    body    Private key encrypted using a temporary intermediate key. This parameter is required for importing an asymmetric key. The value must be encoded using in Base64 and match the following regular expression: ^[0-9a-zA-Z+/=]{200,6144}$
  --expiration_time
    optional    integer    body    Expiration time of the key material. The value is a timestamp expressed in the number of seconds since 00:00:00 UTC on January 1, 1970. KMS will delete the key material within 24 hours after the expiration.
    Example: 1550291833
  --sequence
    optional    string    body    36-byte sequence number of a request message.
    Example: 919c82d4-8046-4722-9094-35c3c6524cff
```

## Examples

1. Run `hcloud KMS ImportKeyMaterial --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud KMS ImportKeyMaterial --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "encrypted_key_material": "value",
    "encrypted_privatekey": "value",
    "expiration_time": 1,
    "import_token": "value",
    "key_id": "value",
    "sequence": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud KMS ImportKeyMaterial --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

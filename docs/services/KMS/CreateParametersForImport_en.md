# CreateParametersForImport

- Description: This API is used to obtain parameters required for importing a key, including an import token and a public key.
- Note: The returned public key type is RSA_2048 by default.

- Service: KMS (KMS)
- API Version: v2
- Request: `POST /v1.0/{{project_id}}/kms/get-parameters-for-import`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --key_id
    required    string    body    Key ID. It should be 36 bytes and match the regular expression **^[0-9a-z]{8}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{12}$**.
    Example: 0d0466b0-e727-4d9c-b35d-f84bb474a37f
  --wrapping_algorithm
    required    string    body    Encryption algorithm of key materials. It can be:
     - RSAES_OAEP_SHA_256
  --sequence
    optional    string    body    36-byte sequence number of a request message.
    Example: 919c82d4-8046-4722-9094-35c3c6524cff
```

## Examples

```bash
hcloud KMS CreateParametersForImport --cli-profile=profileName --project_id=value --key_id=value --wrapping_algorithm=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  key_id
    string    Key ID.
  import_token
    string    Key import token
  expiration_time
    integer    Import parameter expiration time. The timestamp indicates the total seconds past the start of the epoch date (January 1, 1970).
  public_key
    string    Public key of the DEK material, in Base64 format.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "expiration_time": 1501578672,
  "import_token": "AACIBjY2ZTQxYjBmLTY3ZWItNDU4Ny04OTIxLWVhZXXX...",
  "key_id": "bb6a3d22-dc93-47ac-b5bd-88df7ad35f1e",
  "public_key": "MIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCXXX..."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

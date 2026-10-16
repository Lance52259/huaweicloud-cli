# GenerateMac

This API is used to generate a message authentication code.

- Service: KMS (KMS)
- API Version: v2
- Request: `POST /v1.0/{{project_id}}/kms/generate-mac`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --key_id
    required    string    body    Key ID
  --mac_algorithm
    required    string    body    Mac algorithm. **HMAC_SM3** is supported only in China. Possible values are as follows:
    - **HMAC_SHA_256**
    - **HMAC_SHA_384**
    - **HMAC_SHA_512**
    - **HMAC_SM3**
  --message
    required    string    body    Message to be processed. The original message can contain 1 to 4,096 characters. Convert the original message to the Base64 format before importing it.
```

## Examples

```bash
hcloud KMS GenerateMac --cli-profile=profileName --project_id=value --key_id=value --mac_algorithm=value --message=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  key_id
    string    Key ID
  mac_algorithm
    string    Mac algorithm
  mac
    string    Generated Message Authentication Code
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "key_id": "826314dd-1b5b-4037-b976-5f9b7a17df46",
  "mac": "9d266415acf82985bb44daf4990604f1931384c88fd21ef32b202396755dcfd7",
  "mac_algorithm": "HMAC_SHA_256"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

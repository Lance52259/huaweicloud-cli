# CreatePin

This API is used to create a PIN, which is used to create and encrypt a DEK in the level-4 cryptography testing scenario.

- Service: KMS (KMS)
- API Version: v2
- Request: `POST /v1.0/{{project_id}}/kms/create-pin`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --keystore_id
    optional    string    body    Keystore ID. If the ciphertext PIN is specified, the following content must be specified:
    **1**: shared cluster on the management plane
    **2**: shared cluster on the data plane (POD zone)
    **Others**: exclusive to tenants
  --pin_type
    optional    string    body    PIN code type. The default value is **CipherText**. The value can be:
    - **PlainText**
    - **CipherText**
```

## Examples

```bash
hcloud KMS CreatePin --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  pin
    string    Created PIN.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "pin": "020098009EEAFCE122CAA5927D2XXX..."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

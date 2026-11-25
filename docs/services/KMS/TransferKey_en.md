# TransferKey

This API is used to transfer a key from one key space to another.
- **ASSIGN**: Assign the keys to the destination key space. Only symmetric keys are supported, and the keys must not belong to any key space.

- Service: KMS (KMS)
- API Version: v2
- Request: `POST /v1.0/{{project_id}}/kms/key-spaces/transfer-key`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --key_id
    required    string    body    **Definition**
    ID of the key to be transferred.
    **Constraints**
    The value must match the regular expression **^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$**.
    **Range**
    N/A
    **Default Value**
    N/A
  --target_keyspace_id
    required    string    body    **Definition**
    Destination key space ID.
    **Constraints**
    The value must match the regular expression **^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$**.
    **Range**
    N/A
    **Default Value**
    N/A
  --transfer_mode
    optional    string    body    **Definition**
    Transfer mode.
    **Constraints**
    **ASSIGN** mode supports only symmetric keys, and the keys must not belong to any key space. The type of the destination key space must match the type of the keystore to which the keys belong.
    **Range**
    - **ASSIGN**: Assign the keys to the destination key space.
    **Default Value**
    **ASSIGN**
```

## Examples

```bash
hcloud KMS TransferKey --cli-profile=profileName --project_id=value --key_id=value --target_keyspace_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  key_id
    string    **Definition**
    ID of the transferred key.
    **Range**
    N/A
  keyspace_id
    string    **Definition**
    ID of the destination key space to which the key belongs.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "key_id": "bb6a3d22-dc93-47ac-b5bd-88df7ad35f1e",
  "keyspace_id": "18ab79ed-2c9e-411a-bdce-3517e2caac17"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

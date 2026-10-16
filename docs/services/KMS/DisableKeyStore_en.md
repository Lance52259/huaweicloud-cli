# DisableKeyStore

This API is used to disable a dedicated keystore.

- Service: KMS (KMS)
- API Version: v2
- Request: `POST /v1.0/{{project_id}}/keystores/{{keystore_id}}/disable`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --keystore_id
    required    string    path    Keystore ID
```

## Examples

```bash
hcloud KMS DisableKeyStore --cli-profile=profileName --project_id=value --keystore_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  keystore.keystore_id
    string    Keystore ID
  keystore.keystore_state
    string    Keystore status
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "keystore": {
    "keystore_id": "bb6a3d22-dc93-47ac-b5bd-88df7ad35f1e",
    "keystore_state": "3"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

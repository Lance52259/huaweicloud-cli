# ImportCheckpoint

This API is used to synchronize backups for a vault.

- Service: CBR (CBR)
- API Version: v1
- Request: `POST /v3/{{project_id}}/checkpoints/sync`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --sync.auto_trigger
    required    boolean    body    Whether automatic triggering is enabled for this synchronization
  --sync.vault_id
    required    string    body    Hybrid cloud vault ID
```

## Examples

```bash
hcloud CBR ImportCheckpoint --cli-profile=profileName --project_id=value --sync.auto_trigger=true --sync.vault_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  sync.operation_log_id
    string    Whether automatic triggering is enabled
  sync.vault_id
    string    Hybrid cloud vault ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "sync": {
    "operation_log_id": "60baed87-7e30-4bd8-b71c-89e4a4f7547d",
    "vault_id": "8d3a8b28-a697-41e2-8d5d-903669f8a02d"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

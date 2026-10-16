# RollbackSnapshot

This API is used to roll back a snapshot to an EVS disk. Enterprise project authorization is supported.

- Service: EVS (EVS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/cloudsnapshots/{{snapshot_id}}/rollback`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --snapshot_id
    required    string    path    The snapshot ID.
  --rollback.volume_id
    required    string    body    The UUID of the disk to be rolled back.
  --rollback.name
    optional    string    body    The name of the disk to be rolled back.
```

## Examples

```bash
hcloud EVS RollbackSnapshot --cli-profile=profileName --project_id=value --snapshot_id=value --rollback.volume_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 202) fields:

```text
  rollback.volume_id
    string    The UUID of the disk to be rolled back.
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "rollback": {
    "volume_id": "5aa119a8-d25b-45a7-8d1b-88e127885635"
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error": {
    "code": "XXX",
    "message": "XXXX"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

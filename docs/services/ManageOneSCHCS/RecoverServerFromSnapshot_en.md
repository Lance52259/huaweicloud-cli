# RecoverServerFromSnapshot

Restore an ECS using a snapshot.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `POST /rest/orchestration/v3.0/fcecs/servers/{{server_id}}/snapshots/{{snapshot_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --region
    required    string    header    Indicates a region.
  --X-Language
    optional    string    header    Indicates a language information.
  --server_id
    required    string    path    Indicates the ECS ID.
  --snapshot_id
    required    string    path    Indicates the ID of an ECS snapshot.
  --cloud_infra_id
    required    string    query    Indicates the ID of a cloud resource pool.
```

## Examples

1. Run `hcloud ManageOneSCHCS RecoverServerFromSnapshot --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS RecoverServerFromSnapshot --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "server_id": "value",
    "snapshot_id": "value"
  },
  "query": {
    "cloud_infra_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS RecoverServerFromSnapshot --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "task_id": "1"
}
```

## Common Error Codes

No built-in error code data for this service.

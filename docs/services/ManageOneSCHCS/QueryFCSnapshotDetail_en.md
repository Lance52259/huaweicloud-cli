# QueryFCSnapshotDetail

Query details about a single ECS snapshot.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/orchestration/v3.0/fcecs/servers/{{server_id}}/snapshots/{{snapshot_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Language
    optional    string    header    Indicates a language information.
  --server_id
    required    string    path    Indicates the ECS ID.
  --snapshot_id
    required    string    path    Indicates the ECS snapshot ID.
  --cloud_infra_id
    required    string    query    Indicates the ID of a cloud resource pool.
```

## Examples

1. Run `hcloud ManageOneSCHCS QueryFCSnapshotDetail --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS QueryFCSnapshotDetail --skeleton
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
hcloud ManageOneSCHCS QueryFCSnapshotDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "childSnapshots": [],
  "coreNum": 1,
  "createTime": "2019-03-27 08:54:19",
  "description": null,
  "id": "urn",
  "includingMemorySnapshot": false,
  "memorySize": 512,
  "name": "snapshot",
  "needMemoryShot": false,
  "snapProvisionSize": -1,
  "status": "ready",
  "type": "normal",
  "volSnapshots": [],
  "volumeSizeSum": 0
}
```

## Common Error Codes

No built-in error code data for this service.

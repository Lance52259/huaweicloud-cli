# QueryFCSnapshotList

Query the ECS snapshot list.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/orchestration/v3.0/fcecs/servers/{{server_id}}/snapshots`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Language
    optional    string    header    Indicates a language information.
  --server_id
    required    string    path    Indicates the ECS ID.
  --cloud_infra_id
    required    string    query    Indicates the ID of a cloud resource pool.
```

## Examples

```bash
hcloud ManageOneSCHCS QueryFCSnapshotList --cli-profile=profileName --server_id=value --cloud_infra_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "current": {
    "childSnapshots": null,
    "coreNum": 0,
    "createTime": null,
    "description": null,
    "id": "urn",
    "includingMemorySnapshot": false,
    "memorySize": 0,
    "name": "snapshot",
    "needMemoryShot": false,
    "snapProvisionSize": -1,
    "status": null,
    "type": null,
    "volSnapshots": null,
    "volumeSizeSum": 0
  },
  "snapshots": [
    {
      "childSnapshots": null,
      "coreNum": 0,
      "createTime": "2019-03-27 08:54:19",
      "description": null,
      "id": "urn:sites:35F40774:vms:i-0000025B:snapshots:8365641",
      "includingMemorySnapshot": false,
      "memorySize": 0,
      "name": "snapshot",
      "needMemoryShot": false,
      "snapProvisionSize": -1,
      "status": "ready",
      "type": "normal",
      "volSnapshots": null,
      "volumeSizeSum": 0
    }
  ]
}
```

## Common Error Codes

No built-in error code data for this service.

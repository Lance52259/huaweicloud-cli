# QueryDatastoreList

Query the storage list for users to apply for ECSs and cloud EVS disks.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/orchestration/v3.0/fcevs/datastores`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --cloud_infra_id
    required    string    query    Indicates the ID of a cloud resource pool.
  --cluster_id
    optional    string    query    Indicates the cluster ID.
```

## Examples

```bash
hcloud ManageOneSCHCS QueryDatastoreList --cli-profile=profileName --cloud_infra_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "datastores": [
    {
      "actualCapacityGB": "208",
      "actualFreeSizeGB": "197",
      "capacityGB": "208",
      "freeSizeGB": "197",
      "hosts": [
        "urn:sites:310C06F5:hosts:351"
      ],
      "id": "urn:sites:310C06F5:datastores:4",
      "isThin": true,
      "mediaType": null,
      "name": "st02",
      "status": "NORMAL",
      "storageType": "LOCALPOME",
      "usedSizeGB": "0"
    }
  ],
  "total": 1
}
```

## Common Error Codes

No built-in error code data for this service.

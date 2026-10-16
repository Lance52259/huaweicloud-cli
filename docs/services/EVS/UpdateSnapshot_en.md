# UpdateSnapshot

This API is used to update an EVS snapshot. Enterprise project authorization is supported.

- Service: EVS (EVS)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/cloudsnapshots/{{snapshot_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --snapshot_id
    required    string    path    The snapshot ID.
  --snapshot.description
    optional    string    body    The snapshot description. You can enter up to 85 characters.
  --snapshot.name
    optional    string    body    The snapshot name. You can enter up to 64 characters.
```

## Examples

```bash
hcloud EVS UpdateSnapshot --cli-profile=profileName --project_id=value --snapshot_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  snapshot.id
    string    The snapshot ID.
  snapshot.status
    string    The snapshot status. [For details, see [EVS Snapshot Status](https://support.huaweicloud.com/en-us/api-evs/evs_04_0041.html).](tag:hws)[For details, see [EVS Snapshot Status](https://support.huaweicloud.com/intl/en-us/api-evs/evs_04_0041.html).](tag:hws_hk)
  snapshot.name
    string    The snapshot name.
  snapshot.description
    string    The snapshot description.
  snapshot.created_at
    string    The time when the snapshot was created.
    Time format: UTC YYYY-MM-DDTHH:MM:SS.XXXXXX
  snapshot.updated_at
    string    The time when the snapshot was updated.
    Time format: UTC YYYY-MM-DDTHH:MM:SS.XXXXXX
  snapshot.metadata
    object    The snapshot metadata.
  snapshot.volume_id
    string    The ID of the snapshot's source disk.
  snapshot.size
    integer    The snapshot size, in GiB.
  snapshot.os-extended-snapshot-attributes:project_id
    string    The reserved field.
  snapshot.os-extended-snapshot-attributes:progress
    string    The reserved field.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "snapshot": {
    "created_at": "2013-02-25T03:56:53.081642",
    "description": "Daily backup",
    "id": "f9faf7df-fdc1-4093-9ef3-5cba06eef995",
    "metadata": {},
    "name": "snap-001",
    "size": 1,
    "status": "available",
    "updated_at": "2013-02-25T03:56:53.081642",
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

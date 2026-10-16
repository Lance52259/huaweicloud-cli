# ShowSnapshot

This API is used to query details about an EVS snapshot. Enterprise project authorization is supported.

- Service: EVS (EVS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/cloudsnapshots/{{snapshot_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --snapshot_id
    required    string    path    The snapshot ID.
```

## Examples

```bash
hcloud EVS ShowSnapshot --cli-profile=profileName --project_id=value --snapshot_id=value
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
    "created_at": "2013-02-25t04:13:17.000000",
    "description": "daily backup",
    "id": "2bb856e1-b3d8-4432-a858-09e4ce939389",
    "metadata": {},
    "name": "snap-001",
    "os-extended-snapshot-attributes:progress": "100%",
    "os-extended-snapshot-attributes:project_id": "0c2eba2c5af04d3f9e9d0d410b371fde",
    "size": 1,
    "status": "available",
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

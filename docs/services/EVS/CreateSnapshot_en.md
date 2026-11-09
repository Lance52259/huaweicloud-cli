# CreateSnapshot

This API is used to create an EVS snapshot.

- Service: EVS (EVS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/cloudsnapshots`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --snapshot.volume_id
    required    string    body    The source disk ID.
  --snapshot.description
    optional    string    body    The snapshot description, which can contain a maximum of 85 characters.
  --snapshot.force
    optional    boolean    body    The flag for forcibly creating the snapshot. The default value is **false**.
    If this parameter value is **false**, snapshots cannot be forcibly created when the disk status is **attaching**.
    If this parameter value is **true**, snapshots can be forcibly created even when the disk status is **attaching**.
  --snapshot.metadata.{*}
    optional    string    body    The snapshot metadata.
  --snapshot.name
    optional    string    body    The snapshot name. You can enter up to 64 characters.
    
    When a disk backup is created, a snapshot will also be created and named with the **autobk_snapshot_** prefix. Operations cannot be performed on such snapshots.
    Therefore, you are advised not to use **autobk_snapshot_** as the prefix of snapshot names to avoid any inconvenience.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud EVS CreateSnapshot --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EVS CreateSnapshot --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "snapshot": {
      "description": "string",
      "force": true,
      "metadata": {
        "{*}": "value"
      },
      "name": "string",
      "volume_id": "string"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud EVS CreateSnapshot --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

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

### Successful response example (HTTP 202)

```json
{
  "snapshot": {
    "created_at": "2013-02-25T03:56:53.081642",
    "description": "Daily backup",
    "id": "ffa9bc5e-1172-4021-acaf-cdcd78a9584d",
    "metadata": {},
    "name": "snap-001",
    "size": 1,
    "status": "creating",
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

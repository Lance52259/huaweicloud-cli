# AttachBaremetalServerVolume

This API is used to attach EVS disks to a BMS as data disks after the BMS is created if existing disks are insufficient or cannot meet requirements.

- Service: BMS (BMS)
- API Version: v1
- Request: `POST /v1/{{project_id}}/baremetalservers/{{server_id}}/attachvolume`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --server_id
    required    string    path    Specifies the BMS ID.
  --volumeAttachment.volumeId
    required    string    body    Specifies the ID of the disk to be attached to a BMS.You can obtain the disk ID from the EVS console or by calling the Querying EVS Disks API.
  --volumeAttachment.device
    optional    string    body    Specifies the mount point, such as /dev/sda and /dev/sdb.The new disk mount point cannot be the same as an existing one.The mount point must be specified based on the sequence of existing device names. If this parameter is left blank or set to "", the system automatically generates a mount point.
```

## Examples

```bash
hcloud BMS AttachBaremetalServerVolume --cli-profile=profileName --project_id=value --server_id=value --volumeAttachment.volumeId=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    Specifies the task ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "70a599e0-31e7-49b7-b260-868f441e862b"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

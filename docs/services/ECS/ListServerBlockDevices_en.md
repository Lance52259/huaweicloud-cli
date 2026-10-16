# ListServerBlockDevices

This API is used to query information about disks attached to an ECS.

- Service: ECS (ECS)
- API Version: v2
- Request: `GET /v1/{{project_id}}/cloudservers/{{server_id}}/block_device`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --server_id
    required    string    path    Specifies the ECS ID.
```

## Examples

```bash
hcloud ECS ListServerBlockDevices --cli-profile=profileName --project_id=value --server_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  attachableQuantity.free_scsi
    integer    Specifies the number of SCSI disks that can be attached to an ECS.
  attachableQuantity.free_blk
    integer    Specifies the number of virtio_blk disks that can be attached to an ECS.
  attachableQuantity.free_disk
    integer    Specifies the total number of disks that can be attached to an ECS.
  volumeAttachments.[N].bootIndex
    integer    Specifies the EVS disk boot sequence.
    
     - 0 indicates the system disk.
    
     - Non-0 indicates a data disk.
  volumeAttachments.[N].pciAddress
    string    Specifies the PCI address.
  volumeAttachments.[N].volumeId
    string    Specifies the EVS disk ID in UUID format.
  volumeAttachments.[N].device
    string    Specifies the drive letter of the EVS disk, which is the device name of the EVS disk.
  volumeAttachments.[N].serverId
    string    Specifies the ECS ID in UUID format.
  volumeAttachments.[N].id
    string    Specifies the mount ID, which is the same as the EVS disk ID.The value is in UUID format.
  volumeAttachments.[N].size
    integer    Specifies the EVS disk size in GB.
  volumeAttachments.[N].bus
    string    Specifies the disk bus type.
    
    Options: virtio and scsi
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "attachableQuantity": {
    "free_blk": 15,
    "free_disk": 23,
    "free_scsi": 23
  },
  "volumeAttachments": [
    {
      "bootIndex": 0,
      "bus": "virtio",
      "device": "/dev/vda",
      "id": "a26887c6-c47b-4654-abb5-dfadf7d3f803",
      "pciAddress": "0000:02:01.0",
      "serverId": "4d8c3732-a248-40ed-bebc-539a6ffd25c0",
      "size": "40",
      "volumeId": "a26887c6-c47b-4654-abb5-dfadf7d3f803"
    },
    {
      "bootIndex": 1,
      "bus": "virtio",
      "device": "/dev/vdb",
      "id": "a26887c6-c47b-4654-abb5-asdf234r234r",
      "pciAddress": "0000:02:02.0",
      "serverId": "4d8c3732-a248-40ed-bebc-539a6ffd25c0",
      "size": "10",
      "volumeId": "a26887c6-c47b-4654-abb5-asdf234r234r"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

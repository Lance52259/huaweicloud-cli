# ShowServerBlockDevice

This API is used to query a single disk attached to an ECS.

- Service: ECS (ECS)
- API Version: v2
- Request: `GET /v1/{{project_id}}/cloudservers/{{server_id}}/block_device/{{volume_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --server_id
    required    string    path    Specifies the ECS ID.
  --volume_id
    required    string    path    Specifies the EVS disk ID in UUID format.
```

## Examples

```bash
hcloud ECS ShowServerBlockDevice --cli-profile=profileName --project_id=value --server_id=value --volume_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  volumeAttachment.bootIndex
    integer    Specifies the EVS disk boot sequence.
    
     - 0 indicates the system disk.
    
     - Non-0 indicates a data disk.
  volumeAttachment.pciAddress
    string    Specifies the PCI address.
  volumeAttachment.volumeId
    string    Specifies the EVS disk ID in UUID format.
  volumeAttachment.device
    string    Specifies the drive letter of the EVS disk, which is the device name of the EVS disk.
  volumeAttachment.serverId
    string    Specifies the ECS ID in UUID format.
  volumeAttachment.id
    string    Specifies the mount ID, which is the same as the EVS disk ID.The value is in UUID format.
  volumeAttachment.size
    integer    Specifies the EVS disk size in GB.
  volumeAttachment.bus
    string    Specifies the disk bus type.
    
    Options: virtio and scsi
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "volumeAttachment": {
    "bootIndex": 0,
    "bus": "virtio",
    "device": "/dev/vda",
    "id": "bb286b2e-4f3b-4ca0-b7ec-d99df302b011",
    "pciAddress": "",
    "serverId": "da2460e1-8ffd-448a-9b92-c871e6dde6b7",
    "size": 1,
    "volumeId": "bb286b2e-4f3b-4ca0-b7ec-d99df302b011"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

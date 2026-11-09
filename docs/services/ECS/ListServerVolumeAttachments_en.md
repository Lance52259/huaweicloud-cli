# ListServerVolumeAttachments

This API is used to query disk attachments of an ECS.

- Service: ECS (ECS)
- API Version: v2
- Request: `GET /v1/{{project_id}}/cloudservers/{{server_id}}/os-volume_attachments`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --server_id
    required    string    path    Specifies the ECS ID.
```

## Examples

```bash
hcloud ECS ListServerVolumeAttachments --cli-profile=profileName --project_id=value --server_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  volumeAttachments.[N].device
    string    Specifies the drive letter of the EVS disk, which is the device name of the EVS disk.
  volumeAttachments.[N].id
    string    Specifies the mount ID, which is the same as the EVS disk ID.The value is in UUID format.
  volumeAttachments.[N].serverId
    string    Specifies the ECS ID in UUID format.
  volumeAttachments.[N].volumeId
    string    Specifies the EVS disk ID in UUID format.
  volumeAttachments.[N].size
    integer    Specifies the EVS disk size in GB.
  volumeAttachments.[N].pciAddress
    string    Specifies the PCI address.
  volumeAttachments.[N].bootIndex
    integer    Specifies the EVS disk boot sequence.
    
    0 indicates the system disk.
    Non-0 indicates a data disk.
  volumeAttachments.[N].bus
    string    Specifies the disk bus type.
    
    Options: virtio and scsi
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "volumeAttachments": [
    {
      "device": "/dev/sdd",
      "id": "a26887c6-c47b-4654-abb5-dfadf7d3f803",
      "serverId": "4d8c3732-a248-40ed-bebc-539a6ffd25c0",
      "volumeId": "a26887c6-c47b-4654-abb5-dfadf7d3f803"
    },
    {
      "device": "/dev/sdc",
      "id": "a26887c6-c47b-4654-abb5-dfadf7d3f804",
      "serverId": "4d8c3732-a248-40ed-bebc-539a6ffd25c0",
      "volumeId": "a26887c6-c47b-4654-abb5-dfadf7d3f804"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

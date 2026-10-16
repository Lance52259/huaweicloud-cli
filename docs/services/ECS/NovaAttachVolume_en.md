# NovaAttachVolume

This API is used to attach a disk to an ECS.

To view application examples about ECS disk attachment, see [Attaching a Disk to an ECS](https://support.huaweicloud.com/intl/en-us/api-ecs/ecs_04_0004.html).

- Service: ECS (ECS)
- API Version: v2
- Request: `POST /v2.1/{{project_id}}/servers/{{server_id}}/os-volume_attachments`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --server_id
    required    string    path    Specifies the ECS ID.
  --volumeAttachment.volumeId
    required    string    body    Specifies the ID of the disk to be attached. The value is in UUID format.
  --volumeAttachment.device
    optional    string    body    Specifies the device name, such as /dev/sda or /dev/sdb.
    
    The new disk device name cannot be the same as an existing one.
    
    The device name must be specified based on the sequence of existing device names. Otherwise, the system automatically generates one.
    
    NOTE:
    VBD disk device names can only be /dev/vdb through /dev/vdx. You are advised to attach the VBD disks in alphabetical order. Otherwise, the disk drive letters may be incorrect on the ECS.
```

## Examples

```bash
hcloud ECS NovaAttachVolume --cli-profile=profileName --project_id=value --server_id=value --volumeAttachment.volumeId=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  volumeAttachment.device
    string    Specifies the device name.
  volumeAttachment.id
    string    Specifies the disk ID in UUID format.
  volumeAttachment.serverId
    string    Specifies the ID of the target ECS in UUID format.
  volumeAttachment.volumeId
    string    Specifies the attaching ID, which is the same as the UUID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "volumeAttachment": {
    "device": "/dev/sdd",
    "id": "a26887c6-c47b-4654-abb5-dfadf7d3f803",
    "serverId": "4d8c3732-a248-40ed-bebc-539a6ffd25c0",
    "volumeId": "a26887c6-c47b-4654-abb5-dfadf7d3f803"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

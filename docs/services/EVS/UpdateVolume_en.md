# UpdateVolume

This API is used to update the name and description of an EVS disk.

- Service: EVS (EVS)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/cloudvolumes/{{volume_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --volume_id
    required    string    path    The disk ID.
  --volume.description
    optional    string    body    The new description of the disk. **name** and **description** cannot be null at the same time. You can enter up to 85 characters.
  --volume.name
    optional    string    body    The new name of the disk. **name** and **description** cannot be null at the same time. You can enter up to 64 characters.
```

## Examples

```bash
hcloud EVS UpdateVolume --cli-profile=profileName --project_id=value --volume_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  attachments.[N].attached_at
    string    The time when the disk was attached.
    
    Time format: UTC YYYY-MM-DDTHH:MM:SS.XXXXXX
  attachments.[N].attachment_id
    string    The attachment ID.
  attachments.[N].device
    string    The device name.
  attachments.[N].host_name
    string    The name of the physical host housing the cloud server to which the disk is attached.
  attachments.[N].id
    string    The ID of the attached disk.
  attachments.[N].server_id
    string    The ID of the server to which the disk is attached.
  attachments.[N].volume_id
    string    The disk ID.
  availability_zone
    string    The AZ to which the disk belongs.
  bootable
    string    Whether the disk is bootable.
  created_at
    string    The time when the disk was created.
  id
    string    The disk ID.
  links.[N].href
    string    Corresponding shortcut link.
  links.[N].rel
    string    Shortcut link marker name.
  metadata.__system__cmkid
    string    The encryption CMK ID in **metadata**. This parameter is used together with **__system__encrypted** for encryption. The length of **cmkid** is fixed at 36 bytes.
    
    
    >
    [For details about how to obtain the key ID, see [Querying the List of CMKs](https://support.huaweicloud.com/en-us/api-dew/ListKeys.html).](tag:hws)
    [For details about how to obtain the key ID, see [Querying the Key List](https://support.huaweicloud.com/intl/en-us/api-dew/ListKeys.html).](tag:hws_hk)
  metadata.__system__encrypted
    string    The encryption field in **metadata**. The value can be **0** (no encryption) or **1** (encryption).
    If this parameter is not specified, the encryption attribute of the disk is the same as that of the data source. If the disk is not created from a data source, the disk is not encrypted by default.
  metadata.hw:passthrough
    string    - If this parameter value is **true**, the disk device type is SCSI, which allows ECS OSs to directly access the underlying storage media. SCSI reservation commands are supported.
    - If this parameter is set to **false**, the disk device type is VBD, which is also the default type.
    VBD supports only simple SCSI read/write commands.
    - If this parameter is not specified, the disk device type is VBD.
  metadata.orderID
    string    The parameter that describes the disk billing mode in **metadata**.
    If this parameter has a value, the disk is billed on a yearly/monthly basis. If not, the disk is billed on a pay-per-use basis.
  multiattach
    boolean    Whether the disk is shareable.
  name
    string    The disk name.
  os-vol-host-attr:host
    string    The reserved field.
  os-vol-tenant-attr:tenant_id
    string    The ID of the project to which the disk belongs.
  shareable
    string    Whether the disk is shareable.
  size
    integer    The disk size.
  snapshot_id
    string    The snapshot ID.
  source_volid
    string    The reserved field.
  status
    string    The disk status.
  volume_image_metadata
    object    The metadata of the disk image.
    
    > 
    
    > 
    
    >
    >[For details about the **volume_image_metadata** field, see [Querying Image Details (Native OpenStack API)](https://support.huaweicloud.com/en-us/api-ims/ims_03_0703.html).](tag:hws)
    >[For details about the **volume_image_metadata** field, see [Querying Image Details (Native OpenStack API)](https://support.huaweicloud.com/intl/en-us/api-ims/ims_03_0703.html).](tag:hws_hk)
  volume_type
    string    The disk type.
  description
    string    The disk description.
  os-volume-replication:extended_status
    string    The reserved field.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "attachments": [
    {
      "attached_at": "2017-05-23T11:27:38.604815",
      "attachment_id": "011a2bdb-a033-4479-845b-50bd8ed7f4d4",
      "device": "/dev/sdf",
      "id": "36ba39af-3579-4e6e-adfc-b764349c0f77",
      "server_id": "c3d3250c-7ce5-42cc-b620-dd2b63d19ca5",
      "volume_id": "36ba39af-3579-4e6e-adfc-b764349c0f77"
    }
  ],
  "availability_zone": "az-dc-1",
  "bootable": "false",
  "created_at": "2017-05-23T09:49:44.481299",
  "description": "new volume",
  "id": "36ba39af-3579-4e6e-adfc-b764349c0f77",
  "links": [
    {
      "href": "https://volume.region.xxx.xxx-tsi.de/v2/3cfb09080bd944d0b4cdd72ef26857bd/volumes/36ba39af-3579-4e6e-adfc-b764349c0f77",
      "rel": "self"
    },
    {
      "href": "https://volume.region.xxx.xxx-tsi.de/3cfb09080bd944d0b4cdd72ef26857bd/volumes/36ba39af-3579-4e6e-adfc-b764349c0f77",
      "rel": "bookmark"
    }
  ],
  "metadata": {
    "hw:passthrough": "false"
  },
  "multiattach": false,
  "name": "newVolume",
  "shareable": false,
  "size": 10,
  "status": "in-use",
  "volume_type": "SATA"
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

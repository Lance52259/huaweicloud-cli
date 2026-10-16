# ShowVolumeInRecycle

This API is used to query details about a single EVS disk in the recycle bin.

- Service: EVS (EVS)
- API Version: v2
- Request: `GET /v3/{{project_id}}/recycle-bin-volumes/{{volume_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --volume_id
    required    string    path    **Definition**
    The disk ID.
    You can call the [Querying Details About All EVS Disks](evs_04_2006.xml) API to obtain the disk ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

```bash
hcloud EVS ShowVolumeInRecycle --cli-profile=profileName --project_id=value --volume_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  volume.id
    string    **Definition**
    The disk ID.
    **Range**
    N/A
  volume.name
    string    **Definition**
    The disk name.
    **Range**
    N/A
  volume.description
    string    **Definition**
    The disk description.
    **Range**
    N/A
  volume.status
    string    **Definition**
    The disk status. For details, see [EVS Disk Status](evs_04_0040.xml).
    **Range**
    N/A
  volume.attachments.[N].attached_at
    string    The time when the disk was attached.
    
    Time format: UTC YYYY-MM-DDTHH:MM:SS.XXXXXX
  volume.attachments.[N].attachment_id
    string    The attachment ID.
  volume.attachments.[N].device
    string    The device name.
  volume.attachments.[N].host_name
    string    The name of the physical host housing the cloud server to which the disk is attached.
  volume.attachments.[N].id
    string    The ID of the attached disk.
  volume.attachments.[N].server_id
    string    The ID of the server to which the disk is attached.
  volume.attachments.[N].volume_id
    string    The disk ID.
  volume.multiattach
    boolean    **Definition**
    Whether the disk is shareable.
    **Range**
    - **true**: shared disk
    - **false**: non-shared disk
  volume.size
    integer    **Definition**
    The disk capacity, in GiB.
    **Range**
    N/A
  volume.metadata.{*}
    object    **Definition**
    The disk metadata information. Callers can add or remove the metadata information.
    **Range**
    The keys of this parameter used in EVS are described as follows:
    - __system__cmkid
    
      The encryption CMK ID in **metadata**. This parameter is used together with **__system__encrypted** for encryption. The length of **cmkid** is fixed at 36 bytes.
    
      For details about how to obtain the key ID, see [Querying the List of CMKs](https://support.huaweicloud.com/en-us/api-dew/ListKeys.html).
      
    
    
    - __system__encrypted
    
      The encryption field in **metadata**. The value can be **0** (no encryption) or **1** (encryption).
    
      If this parameter is not specified, the encryption attribute of the disk is the same as that of the data source. If the disk is not created from a data source, the disk is not encrypted by default.
    
    
    - hw:passthrough
    
      - If this parameter value is **true**, the disk device type is SCSI, which allows ECS OSs to directly access the underlying storage media and supports SCSI reservation commands.
    
      - If this parameter value is **false**, the disk device type is VBD (default device type), which supports only simple SCSI read/write commands.
    
      - If this parameter is not specified, the disk device type is VBD.
  volume.bootable
    string    **Definition**
    Whether the disk is bootable.
    **Range**
    - **true**: The disk is bootable.
    - **false**: The disk is not bootable.
  volume.tags.{*}
    string    **Definition**
    The disk tags.
    **Range**
    N/A
  volume.availability_zone
    string    **Definition**
    The AZ to which the disk belongs.
    **Range**
    N/A
  volume.created_at
    string    **Definition**
    The time when the disk was created.
    **Range**
    Time format: UTC YYYY-MM-DDTHH:MM:SS.XXXXXX
  volume.service_type
    string    **Definition**
    The service to which the disk belongs.
    **Range**
    - **EVS**
    - **DSS**
  volume.updated_at
    string    **Definition**
    The time when the disk information was updated.
    **Range**
    Time format: UTC YYYY-MM-DDTHH:MM:SS.XXXXXX
  volume.volume_type
    string    **Definition**
    The disk type.
    **Range**
    The value can be **SATA**, **SAS**, **GPSSD**, **SSD**, **ESSD**, **GPSSD2**, or **ESSD2**.
    
    
    - **SATA**: the common I/O type (end-of-sale)
    - **SAS**: the high I/O type
    - **GPSSD**: the general purpose SSD type
    - **SSD**: the ultra-high I/O type
    - **ESSD**: the extreme SSD type
    - **GPSSD2**: the general purpose SSD V2 type
    - **ESSD2**: the extreme SSD V2 type
  volume.enterprise_project_id
    string    **Definition**
    The enterprise project ID.
    **Range**
    N/A
  volume.plan_delete_at
    string    **Definition**
    The time when a deleted disk will be permanently removed from the recycle bin.
    **Range**
    Time format: UTC YYYY-MM-DDTHH:MM:SS.XXXXXX
  volume.pre_deleted_at
    string    **Definition**
    The time when a disk was moved to the recycle bin.
    **Range**
    Time format: UTC YYYY-MM-DDTHH:MM:SS.XXXXXX
  volume.dedicated_storage_id
    string    **Definition**
    The ID of the dedicated storage pool housing the disk.
    **Range**
    N/A
  volume.dedicated_storage_name
    string    **Definition**
    The name of the dedicated storage pool housing the disk.
    **Range**
    N/A
  volume.volume_image_metadata.{*}
    object    **Definition**
    The metadata of the disk image.
    For details about the **volume_image_metadata** field, see [Querying Image Details (Native OpenStack API)](https://support.huaweicloud.com/en-us/api-ims/ims_03_0703.html).
    
    **Range**
    N/A
  volume.wwn
    string    **Definition**
    The disk's unique identifier.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "volume": {
    "availability_zone": "AZ2",
    "bootable": "false",
    "created_at": "2019-01-15T01:48:07.432000",
    "enterprise_project_id": "0",
    "id": "552f3de0-5a22-49a6-9e99-18b1e9cd6b71",
    "metadata": {
      "hw:passthrough": "true",
      "readonly": "False"
    },
    "multiattach": false,
    "name": "IaaS_Universal_Tenant_Basic_Computing_BMS_503_0",
    "plan_delete_at": "2019-01-22T01:54:30.255000",
    "pre_deleted_at": "2019-01-15T01:54:30.255000",
    "service_type": "EVS",
    "size": 10,
    "status": "restorable",
    "tags": {},
    "updated_at": "2019-01-15T01:54:35.369000",
    "volume_image_metadata": {},
    "volume_type": "SATA",
    "wwn": "6888603000026e18fa16988434130925"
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

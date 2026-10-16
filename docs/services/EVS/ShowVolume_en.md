# ShowVolume

This API is used to query details about a single EVS disk. Enterprise project authorization is supported.

- Service: EVS (EVS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/cloudvolumes/{{volume_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --volume_id
    required    string    path    The disk ID.
```

## Examples

```bash
hcloud EVS ShowVolume --cli-profile=profileName --project_id=value --volume_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  volume.id
    string    The disk ID.
  volume.links.[N].href
    string    Corresponding shortcut link.
  volume.links.[N].rel
    string    Shortcut link marker name.
  volume.name
    string    The disk name.
  volume.status
    string    The disk status. For details, see [[EVS Disk Status](https://support.huaweicloud.com/en-us/api-evs/evs_04_0040.html).](tag:hws)[[EVS Disk Status](https://support.huaweicloud.com/intl/en-us/api-evs/evs_04_0040.html).](tag:hws_hk)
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
  volume.availability_zone
    string    The AZ to which the disk belongs.
  volume.os-vol-host-attr:host
    string    The reserved field.
  volume.source_volid
    string    The source disk ID. This parameter has a value if the disk is created from a source disk.
    
    This field is currently not supported.
  volume.snapshot_id
    string    The snapshot ID. This parameter has a value if the disk is created from a snapshot.
  volume.description
    string    The disk description.
  volume.created_at
    string    The time when the disk was created.
    Time format: UTC YYYY-MM-DDTHH:MM:SS.XXXXXX
  volume.os-vol-tenant-attr:tenant_id
    string    The ID of the tenant to which the disk belongs. The tenant ID is the same as the project ID.
  volume.volume_image_metadata.{*}
    object    The metadata of the disk image.
    
    
    > 
    
    >
    >[For details about the **volume_image_metadata** field, see [Querying Image Details (Native OpenStack API)](https://support.huaweicloud.com/en-us/api-ims/ims_03_0703.html).](tag:hws)
    >[For details about the **volume_image_metadata** field, see [Querying Image Details (Native OpenStack API)](https://support.huaweicloud.com/intl/en-us/api-ims/ims_03_0703.html).](tag:hws_hk)
  volume.volume_type
    string    The disk type.
    
    
    The value can be **SATA**, **SAS**, **GPSSD**, **SSD**, **ESSD**, **GPSSD2**, or **ESSD2**.
    
    - **SATA**: the common I/O type (sold out)
    - **SAS**: the high I/O type
    - **GPSSD**: the general purpose SSD type
    - **SSD**: the ultra-high I/O type
    - **ESSD**: the extreme SSD type
    - **GPSSD2**: the general purpose SSD V2 type
    - **ESSD2**: the extreme SSD V2 type
  volume.size
    integer    The disk size, in GiB.
  volume.consistencygroup_id
    string    The reserved field.
  volume.bootable
    string    Whether the disk is bootable.
    **true**: The disk is bootable.
    **false**: The disk is not bootable.
  volume.metadata.{*}
    object    The disk metadata.
    **__system__cmkid**: The encryption CMK ID in **metadata**. This parameter is used together with **__system__encrypted** for encryption. The length of the CMK ID is fixed at 36 bytes.
    > 
    
    >
    [For details about how to obtain the key ID, see [Querying the List of CMKs](https://support.huaweicloud.com/en-us/api-dew/ListKeys.html).](tag:hws)
    [For details about how to obtain the key ID, see [Querying the Key List](https://support.huaweicloud.com/intl/en-us/api-dew/ListKeys.html).](tag:hws_hk)
    
    
    __system__encrypted
    
    The encryption field in **metadata**. The value can be **0** (no encryption) or **1** (encryption).
    
    If this parameter is not specified, the encryption attribute of the disk is the same as that of the data source. If the disk is not created from a data source, the disk is not encrypted by default.
    
    
    full_clone
    
    The creation method when the disk is created from a snapshot.
    
    - **0**: linked clone
    
    - **1**: full clone
    
    
    hw:passthrough
    
    - If this parameter value is **true**, the disk device type is SCSI, which allows ECS OSs to directly access the underlying storage media and supports SCSI reservation commands.
    
    - If this parameter is set to **false**, the disk device type is VBD, which is also the default type.
    VBD supports only simple SCSI read/write commands.
    
    - If this parameter is not specified, the disk device type is VBD.
    
    
    orderID
    
    The parameter that describes the disk billing mode in **metadata**.
    
    If this parameter has a value, the disk is billed on a yearly/monthly basis. If this parameter is not specified, the disk is billed on a pay-per-use basis.
  volume.updated_at
    string    The time when the disk was updated.
    Time format: UTC YYYY-MM-DDTHH:MM:SS.XXXXXX
  volume.encrypted
    boolean    This field is currently not supported.
  volume.replication_status
    string    The reserved field.
  volume.os-volume-replication:extended_status
    string    The reserved field.
  volume.os-vol-mig-status-attr:migstat
    string    The reserved field.
  volume.os-vol-mig-status-attr:name_id
    string    The reserved field.
  volume.shareable
    string    Whether the disk is shareable. The value can be **true** (shareable) or **false** (non-shareable).
    This field has been deprecated. Use **multiattach**.
  volume.user_id
    string    The reserved field.
  volume.service_type
    string    The service type. Supported services are **EVS**, **DSS**, and **DESS**.
  volume.multiattach
    boolean    Whether the disk is shareable.
  volume.dedicated_storage_id
    string    The ID of the dedicated storage pool housing the disk.
  volume.dedicated_storage_name
    string    The name of the dedicated storage pool housing the disk.
  volume.tags.{*}
    string    The disk tags.
    This field has values if the disk has tags. Or, it is left empty.
  volume.wwn
    string    The unique identifier used when attaching the disk.
  volume.enterprise_project_id
    string    The ID of the enterprise project that the disk has been added to.
    
    
    > 
    
    >
    [For details about how to obtain enterprise project IDs and enterprise project features, see [Enterprise Center Overview](https://support.huaweicloud.com/en-us/usermanual-em/en-us_topic_0123692049.html).](tag:hws)
    [For details about how to obtain enterprise project IDs and enterprise project features, see [Overview](https://support.huaweicloud.com/intl/en-us/usermanual-em/en-us_topic_0123692049.html).](tag:hws_hk)
  volume.serial_number
    string    The disk serial number.
    This field is returned only for non-HyperMetro SCSI disks and is used for disk mapping in the VM.
  volume.iops.frozened
    boolean    The frozen tag.
  volume.iops.id
    string    The ID of the disk IOPS.
  volume.iops.total_val
    integer    The IOPS.
  volume.throughput.frozened
    boolean    The frozen tag.
  volume.throughput.id
    string    The throughput ID.
  volume.throughput.total_val
    integer    The throughput.
  volume.root_resource_type
    string    The root resource type.
  volume.root_resource_id
    string    The root resource ID.
  volume.parent_resource_type
    string    The parent resource type.
  volume.parent_resource_id
    string    The parent resource ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "volume": {
    "attachments": [],
    "availability_zone": "az-dc-1",
    "bootable": "false",
    "created_at": "2016-02-03T02:19:11.723797",
    "description": "auto-created_from_restore_from_backup",
    "id": "591ac654-26d8-41be-bb77-4f90699d2d41",
    "links": [
      {
        "href": "https://volume.az0.dc1.domainname.com/v2/40acc331ac784f34842ba4f08ff2be48/volumes/591ac654-26d8-41be-bb77-4f90699d2d41",
        "rel": "self"
      },
      {
        "href": "https://volume.az0.dc1.domainname.com/40acc331ac784f34842ba4f08ff2be48/volumes/591ac654-26d8-41be-bb77-4f90699d2d41",
        "rel": "bookmark"
      }
    ],
    "metadata": {},
    "multiattach": true,
    "name": "restore_backup_0115efb3-678c-4a9e-bff6-d3cd278238b9",
    "os-vol-host-attr:host": "az-dc-1#SSD",
    "os-vol-tenant-attr:tenant_id": "40acc331ac784f34842ba4f08ff2be48",
    "replication_status": "disabled",
    "service_type": "EVS",
    "size": 40,
    "status": "available",
    "tags": {
      "key1": "value1",
      "key2": "value2"
    },
    "updated_at": "2016-02-03T02:19:29.895237",
    "user_id": "fd03ee73295e45478d88e15263d2ee4e",
    "wwn": " 688860300000d136fa16f48f05992360"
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

# ListVolumes

This API is used to query details about all EVS disks.

- Service: EVS (EVS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/cloudvolumes/detail`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --availability_zone
    optional    string    query    The AZ information.
  --bootable
    optional    boolean    query    Whether the disk is a boot disk or system disk. **true** indicates that the disk is a boot disk or system disk, and **false** indicates that the disk is a data disk.
  --dedicated_storage_id
    optional    string    query    The dedicated storage pool ID. All disks in the dedicated storage pool can be filtered by exact match.
  --dedicated_storage_name
    optional    string    query    The dedicated storage pool name. All disks in the dedicated storage pool can be filtered by fuzzy match.
  --enterprise_project_id
    optional    string    query    The enterprise project ID, which is used for filtering.
    
    If **all_granted_eps** is transferred, the disks in all enterprise projects that are within the permission scope will be queried.
    
    
    > 
    
    >
    For details about how to obtain enterprise project IDs and enterprise project features, see [Overview](https://support.huaweicloud.com/intl/en-us/usermanual-em/en-us_topic_0123692049.html).
  --id
    optional    string    query    The disk ID.
  --ids
    optional    string    query    The disk IDs. The value is in the *ids=['id1','id2',...,'idx']* format. In the response, the **ids** value contains valid disk IDs only. Invalid disk IDs are ignored.
    The details about a maximum of 60 disks can be queried.
    If **id** and **ids** are both specified in the request, **id** will be ignored.
  --limit
    optional    integer    query    The maximum number of query results that can be returned. The default value is **1000**.
  --marker
    optional    string    query    The pagination query by disk ID. Data on the first page is queried by default. When a disk ID is specified in **marker**, information of all disks following the specified disk is queried. (Information of the specified disk is not included in the query results.)
  --metadata
    optional    string    query    The disk metadata.
  --multiattach
    optional    boolean    query    Whether the disk is shareable.
    **true**: The disk is shareable.
    **false**: The disk is not shareable.
  --name
    optional    string    query    The disk name.
  --not_metadata
    optional    string    query    Return the disk not contain metadata.
  --offset
    optional    integer    query    The query offset.
    This parameter is used together with **limit* when you query EVS disks. For example, there are a total of 30 EVS disk. If you set **offset** to **11** and **limit** to **10**, the query starts from the twelfth disk, and a maximum of 10 disks can be queried at a time.
  --server_id
    optional    string    query    The server ID.
  --service_type
    optional    string    query    The service type. Supported services are **EVS**, **DSS**, and **DESS**.
  --sort_dir
    optional    string    query    The result sorting order. The default value is **desc**.
    **desc**: the descending order
    **asc**: the ascending order
  --sort_key
    optional    string    query    The keyword based on which the returned results are sorted. The value can be **id**, **status**, **size**, or **created_at**, and the default value is **created_at**.
  --status
    optional    string    query    The disk status. For details, see [EVS Disk Status](https://support.huaweicloud.com/intl/en-us/api-evs/evs_04_0040.html).
  --volume_type_id
    optional    string    query    The disk type ID. To obtain the ID, see the value of **id** in the table for describing the **volume_types** parameter in [Querying EVS Disk Types](https://support.huaweicloud.com/intl/en-us/api-evs/evs_04_3035.html)..
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud EVS ListVolumes --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EVS ListVolumes --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "availability_zone": "value",
    "bootable": true,
    "dedicated_storage_id": "value",
    "dedicated_storage_name": "value",
    "enterprise_project_id": "value",
    "id": "value",
    "ids": "value",
    "limit": 1,
    "marker": "value",
    "metadata": "value",
    "multiattach": true,
    "name": "value",
    "not_metadata": "value",
    "offset": 1,
    "server_id": "value",
    "service_type": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "status": "value",
    "volume_type_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud EVS ListVolumes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    The number of queried disks. This value is not affected by the pagination.
  volumes_links.[N].href
    string    Corresponding shortcut link.
  volumes_links.[N].rel
    string    Shortcut link marker name.
  volumes.[N].id
    string    The disk ID.
  volumes.[N].links.[N].href
    string    Corresponding shortcut link.
  volumes.[N].links.[N].rel
    string    Shortcut link marker name.
  volumes.[N].name
    string    The disk name.
  volumes.[N].status
    string    The disk status. For details, see [[EVS Disk Status](https://support.huaweicloud.com/en-us/api-evs/evs_04_0040.html).](tag:hws)[[EVS Disk Status](https://support.huaweicloud.com/intl/en-us/api-evs/evs_04_0040.html).](tag:hws_hk)
  volumes.[N].attachments.[N].attached_at
    string    The time when the disk was attached.
    
    Time format: UTC YYYY-MM-DDTHH:MM:SS.XXXXXX
  volumes.[N].attachments.[N].attachment_id
    string    The attachment ID.
  volumes.[N].attachments.[N].device
    string    The device name.
  volumes.[N].attachments.[N].host_name
    string    The name of the physical host housing the cloud server to which the disk is attached.
  volumes.[N].attachments.[N].id
    string    The ID of the attached disk.
  volumes.[N].attachments.[N].server_id
    string    The ID of the server to which the disk is attached.
  volumes.[N].attachments.[N].volume_id
    string    The disk ID.
  volumes.[N].availability_zone
    string    The AZ to which the disk belongs.
  volumes.[N].os-vol-host-attr:host
    string    The reserved field.
  volumes.[N].source_volid
    string    The source disk ID. This parameter has a value if the disk is created from a source disk.
    
    This field is currently not supported.
  volumes.[N].snapshot_id
    string    The snapshot ID. This parameter has a value if the disk is created from a snapshot.
  volumes.[N].description
    string    The disk description.
  volumes.[N].created_at
    string    The time when the disk was created.
    Time format: UTC YYYY-MM-DDTHH:MM:SS.XXXXXX
  volumes.[N].os-vol-tenant-attr:tenant_id
    string    The ID of the tenant to which the disk belongs. The tenant ID is the same as the project ID.
  volumes.[N].volume_image_metadata.{*}
    object    The metadata of the disk image.
    
    
    > 
    
    >
    >[For details about the **volume_image_metadata** field, see [Querying Image Details (Native OpenStack API)](https://support.huaweicloud.com/en-us/api-ims/ims_03_0703.html).](tag:hws)
    >[For details about the **volume_image_metadata** field, see [Querying Image Details (Native OpenStack API)](https://support.huaweicloud.com/intl/en-us/api-ims/ims_03_0703.html).](tag:hws_hk)
  volumes.[N].volume_type
    string    The disk type.
    
    
    The value can be **SATA**, **SAS**, **GPSSD**, **SSD**, **ESSD**, **GPSSD2**, or **ESSD2**.
    
    - **SATA**: the common I/O type (sold out)
    - **SAS**: the high I/O type
    - **GPSSD**: the general purpose SSD type
    - **SSD**: the ultra-high I/O type
    - **ESSD**: the extreme SSD type
    - **GPSSD2**: the general purpose SSD V2 type
    - **ESSD2**: the extreme SSD V2 type
  volumes.[N].size
    integer    The disk size, in GiB.
  volumes.[N].consistencygroup_id
    string    The reserved field.
  volumes.[N].bootable
    string    Whether the disk is bootable.
    **true**: The disk is bootable.
    **false**: The disk is not bootable.
  volumes.[N].metadata.{*}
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
  volumes.[N].updated_at
    string    The time when the disk was updated.
    Time format: UTC YYYY-MM-DDTHH:MM:SS.XXXXXX
  volumes.[N].encrypted
    boolean    This field is currently not supported.
  volumes.[N].replication_status
    string    The reserved field.
  volumes.[N].os-volume-replication:extended_status
    string    The reserved field.
  volumes.[N].os-vol-mig-status-attr:migstat
    string    The reserved field.
  volumes.[N].os-vol-mig-status-attr:name_id
    string    The reserved field.
  volumes.[N].shareable
    string    Whether the disk is shareable. The value can be **true** (shareable) or **false** (non-shareable).
    This field has been deprecated. Use **multiattach**.
  volumes.[N].user_id
    string    The reserved field.
  volumes.[N].service_type
    string    The service type. Supported services are **EVS**, **DSS**, and **DESS**.
  volumes.[N].multiattach
    boolean    Whether the disk is shareable.
  volumes.[N].dedicated_storage_id
    string    The ID of the dedicated storage pool housing the disk.
  volumes.[N].dedicated_storage_name
    string    The name of the dedicated storage pool housing the disk.
  volumes.[N].tags.{*}
    string    The disk tags.
    This field has values if the disk has tags. Or, it is left empty.
  volumes.[N].wwn
    string    The unique identifier used when attaching the disk.
  volumes.[N].enterprise_project_id
    string    The ID of the enterprise project that the disk has been added to.
    
    
    > 
    
    >
    [For details about how to obtain enterprise project IDs and enterprise project features, see [Enterprise Center Overview](https://support.huaweicloud.com/en-us/usermanual-em/en-us_topic_0123692049.html).](tag:hws)
    [For details about how to obtain enterprise project IDs and enterprise project features, see [Overview](https://support.huaweicloud.com/intl/en-us/usermanual-em/en-us_topic_0123692049.html).](tag:hws_hk)
  volumes.[N].serial_number
    string    The disk serial number.
    This field is returned only for non-HyperMetro SCSI disks and is used for disk mapping in the VM.
  volumes.[N].iops.frozened
    boolean    The frozen tag.
  volumes.[N].iops.id
    string    The ID of the disk IOPS.
  volumes.[N].iops.total_val
    integer    The IOPS.
  volumes.[N].throughput.frozened
    boolean    The frozen tag.
  volumes.[N].throughput.id
    string    The throughput ID.
  volumes.[N].throughput.total_val
    integer    The throughput.
  volumes.[N].root_resource_type
    string    The root resource type.
  volumes.[N].root_resource_id
    string    The root resource ID.
  volumes.[N].parent_resource_type
    string    The parent resource type.
  volumes.[N].parent_resource_id
    string    The parent resource ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "volumes": [
    {
      "attachments": [],
      "availability_zone": "az-dc-1",
      "bootable": "false",
      "created_at": "2016-05-25T02:42:10.856332",
      "id": "b104b8db-170d-441b-897a-3c8ba9c5a214",
      "links": [
        {
          "href": "https://volume.localdomain.com:8776/v2/dd14c6ac581f40059e27f5320b60bf2f/volumes/b104b8db-170d-441b-897a-3c8ba9c5a214",
          "rel": "self"
        },
        {
          "href": "https://volume.localdomain.com:8776/dd14c6ac581f40059e27f5320b60bf2f/volumes/b104b8db-170d-441b-897a-3c8ba9c5a214",
          "rel": "bookmark"
        }
      ],
      "metadata": {},
      "multiattach": false,
      "name": "zjb_u25_test",
      "os-vol-host-attr:host": "pod01.xxx#SATA",
      "os-vol-tenant-attr:tenant_id": "dd14c6ac581f40059e27f5320b60bf2f",
      "replication_status": "disabled",
      "service_type": "EVS",
      "size": 1,
      "status": "available",
      "updated_at": "2016-05-25T02:42:22.341984",
      "user_id": "b0524e8342084ef5b74f158f78fc3049",
      "volume_image_metadata": {},
      "volume_type": "SATA",
      "wwn": " 688860300000d136fa16f48f05992360"
    }
  ],
  "volumes_links": [
    {
      "href": "https://volume.localdomain.com:8776/v2/dd14c6ac581f40059e27f5320b60bf2f/volumes/detail?limit=1\u0026marker=b104b8db-170d-441b-897a-3c8ba9c5a214",
      "rel": "next"
    }
  ]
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

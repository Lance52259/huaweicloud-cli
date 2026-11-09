# ListVolumesByTags

This API is used to query the details of EVS disks by tag.

- Service: EVS (EVS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/cloudvolumes/resource_instances/action`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --action
    required    string    body    The operation identifier.
    
    To query the details of disks by tag, use **filter**.
  --tags.[N].key
    required    string    body    The tag key.
  --tags.[N].values.[N]
    required    array<string>    body    The tag value.
    
    
    A tag list can contain a maximum of 10 values.
    
    Tag values in a tag list must be unique.
    
    If the tag value list is empty, disks that contain any key can be queried. When there are multiple values and the key requirements are met, disks that have any of the specified values are queried.
  --limit
    optional    integer    body    The number of query records. The value ranges from **1** to **1000**, and the default value is **1000**. The returned value cannot exceed this limit.
  --matches.[N].key
    optional    string    body    The key. Options are as follows:
    **resource_name**
    **service_type**
  --matches.[N].value
    optional    string    body    The value, which can contain a maximum of 255 characters.
    If **resource_name** is specified for **key**, the tag value uses a fuzzy match.
  --offset
    optional    integer    body    The index location. The minimum value is **0**, which is also the default value. The first record in the query result is the "offset+1" record that meets the query criteria. For example, there are a total of 30 EVS disk. If you set **offset** to **11** and **limit** to **10**, the query starts from the twelfth disk, and a maximum of 10 disks can be queried at a time.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud EVS ListVolumesByTags --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EVS ListVolumesByTags --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": "filter",
    "limit": 0,
    "matches": [
      {
        "key": "resource_name",
        "value": "string"
      }
    ],
    "offset": 0,
    "tags": [
      {
        "key": "string",
        "values": [
          {}
        ]
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud EVS ListVolumesByTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    The number of disks that meet the query criteria.
  resources.[N].resource_id
    string    The resource ID.
  resources.[N].resource_name
    string    The resource name.
  resources.[N].resource_detail.id
    string    The disk ID.
  resources.[N].resource_detail.links.[N].href
    string    Corresponding shortcut link.
  resources.[N].resource_detail.links.[N].rel
    string    Shortcut link marker name.
  resources.[N].resource_detail.name
    string    The disk name.
  resources.[N].resource_detail.status
    string    The disk status. For details, see [[EVS Disk Status](https://support.huaweicloud.com/en-us/api-evs/evs_04_0040.html).](tag:hws)[[EVS Disk Status](https://support.huaweicloud.com/intl/en-us/api-evs/evs_04_0040.html).](tag:hws_hk)
  resources.[N].resource_detail.attachments.[N].attached_at
    string    The time when the disk was attached.
    
    Time format: UTC YYYY-MM-DDTHH:MM:SS.XXXXXX
  resources.[N].resource_detail.attachments.[N].attachment_id
    string    The attachment ID.
  resources.[N].resource_detail.attachments.[N].device
    string    The device name.
  resources.[N].resource_detail.attachments.[N].host_name
    string    The name of the physical host housing the cloud server to which the disk is attached.
  resources.[N].resource_detail.attachments.[N].id
    string    The ID of the attached disk.
  resources.[N].resource_detail.attachments.[N].server_id
    string    The ID of the server to which the disk is attached.
  resources.[N].resource_detail.attachments.[N].volume_id
    string    The disk ID.
  resources.[N].resource_detail.availability_zone
    string    The AZ to which the disk belongs.
  resources.[N].resource_detail.os-vol-host-attr:host
    string    The reserved field.
  resources.[N].resource_detail.source_volid
    string    The source disk ID. This parameter has a value if the disk is created from a source disk.
    
    This field is currently not supported.
  resources.[N].resource_detail.snapshot_id
    string    The snapshot ID. This parameter has a value if the disk is created from a snapshot.
  resources.[N].resource_detail.description
    string    The disk description.
  resources.[N].resource_detail.created_at
    string    The time when the disk was created.
    Time format: UTC YYYY-MM-DDTHH:MM:SS.XXXXXX
  resources.[N].resource_detail.os-vol-tenant-attr:tenant_id
    string    The ID of the tenant to which the disk belongs. The tenant ID is the same as the project ID.
  resources.[N].resource_detail.volume_image_metadata.{*}
    object    The metadata of the disk image.
    
    >
     >[For details about the **volume_image_metadata** field, see [Querying Image Details (Native OpenStack API)](https://support.huaweicloud.com/en-us/api-ims/ims_03_0703.html).](tag:hws)
    >[For details about the **volume_image_metadata** field, see [Querying Image Details (Native OpenStack API)](https://support.huaweicloud.com/intl/en-us/api-ims/ims_03_0703.html).](tag:hws_hk)
  resources.[N].resource_detail.volume_type
    string    The disk type.
    The value can be **SSD**, **SAS**, or **SATA**.
    - **SSD**: the ultra-high I/O type
    - **SAS**: the high I/O type
    - **SATA**: the common I/O type
  resources.[N].resource_detail.size
    integer    The disk size, in GiB.
  resources.[N].resource_detail.consistencygroup_id
    string    The reserved field.
  resources.[N].resource_detail.bootable
    string    Whether the disk is bootable.
    **true**: The disk is bootable.
    **false**: The disk is not bootable.
  resources.[N].resource_detail.metadata.__system__cmkid
    string    The encryption CMK ID in **metadata**. This parameter is used together with **__system__encrypted** for encryption. The length of **cmkid** is fixed at 36 bytes.
    
    
    >
    [For details about how to obtain the key ID, see [Querying the List of CMKs](https://support.huaweicloud.com/en-us/api-dew/ListKeys.html).](tag:hws)
    [For details about how to obtain the key ID, see [Querying the Key List](https://support.huaweicloud.com/intl/en-us/api-dew/ListKeys.html).](tag:hws_hk)
  resources.[N].resource_detail.metadata.__system__encrypted
    string    The encryption field in **metadata**. The value can be **0** (no encryption) or **1** (encryption).
    If this parameter is not specified, the encryption attribute of the disk is the same as that of the data source. If the disk is not created from a data source, the disk is not encrypted by default.
  resources.[N].resource_detail.metadata.hw:passthrough
    string    - If this parameter value is **true**, the disk device type is SCSI, which allows ECS OSs to directly access the underlying storage media. SCSI reservation commands are supported.
    - If this parameter is set to **false**, the disk device type is VBD, which is also the default type.
    VBD supports only simple SCSI read/write commands.
    - If this parameter is not specified, the disk device type is VBD.
  resources.[N].resource_detail.metadata.orderID
    string    The parameter that describes the disk billing mode in **metadata**.
    If this parameter has a value, the disk is billed on a yearly/monthly basis. If not, the disk is billed on a pay-per-use basis.
  resources.[N].resource_detail.updated_at
    string    The time when the disk was updated.
    Time format: UTC YYYY-MM-DDTHH:MM:SS.XXXXXX
  resources.[N].resource_detail.encrypted
    boolean    This field is currently not supported.
  resources.[N].resource_detail.replication_status
    string    The reserved field.
  resources.[N].resource_detail.os-volume-replication:extended_status
    string    The reserved field.
  resources.[N].resource_detail.os-vol-mig-status-attr:migstat
    string    The reserved field.
  resources.[N].resource_detail.os-vol-mig-status-attr:name_id
    string    The reserved field.
  resources.[N].resource_detail.shareable
    boolean    Whether the disk is shareable. The value can be **true** (shareable) or **false** (non-shareable).
    This field has been deprecated. Use **multiattach**.
  resources.[N].resource_detail.user_id
    string    The reserved field.
  resources.[N].resource_detail.service_type
    string    The service type. Supported services are **EVS**, **DSS**, and **DESS**.
  resources.[N].resource_detail.multiattach
    boolean    Whether the disk is shareable.
  resources.[N].resource_detail.dedicated_storage_id
    string    The ID of the dedicated storage pool housing the disk.
  resources.[N].resource_detail.dedicated_storage_name
    string    The name of the dedicated storage pool housing the disk.
  resources.[N].resource_detail.tags.{*}
    string    The disk tags.
    This field has values if the disk has tags. Or, it is left empty.
  resources.[N].resource_detail.wwn
    string    The unique identifier used when attaching the disk.
  resources.[N].resource_detail.enterprise_project_id
    string    The ID of the enterprise project that the disk has been added to.
    
    >
    For more details about enterprise projects and how to obtain enterprise project IDs, see [[Enterprise Center Overview](https://support.huaweicloud.com/en-us/usermanual-em/en-us_topic_0123692049.html).](tag:hws). [[Overview](https://support.huaweicloud.com/intl/en-us/usermanual-em/en-us_topic_0123692049.html).](tag:hws_hk).
  resources.[N].tags.[N].{*}
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "resources": [
    {
      "resource_detail": {
        "attachments": [
          {
            "attached_at": "2019-08-06T07:00:21.842812",
            "attachment_id": "1335f039-7a42-4d1e-be49-ac584db0ba0b",
            "device": "/dev/vda",
            "id": "7fa6b592-ac75-460d-a28a-bb17429d1eb2",
            "server_id": "2080869e-ba46-4ea5-b45e-3191ac0f1d54",
            "volume_id": "7fa6b592-ac75-460d-a28a-bb17429d1eb2"
          }
        ],
        "availability_zone": "kvmxen.dc1",
        "bootable": "true",
        "created_at": "2019-08-06T06:59:03.056682",
        "description": "",
        "enterprise_project_id": "0",
        "id": "7fa6b592-ac75-460d-a28a-bb17429d1eb2",
        "links": [
          {
            "href": "https://volume.Region.dc1.domainname.com/v2/051375756c80d5eb2ff0c014498645fb/volumes/7fa6b592-ac75-460d-a28a-bb17429d1eb2",
            "rel": "self"
          },
          {
            "href": "https://volume.Region.dc1.domainname.com/051375756c80d5eb2ff0c014498645fb/volumes/7fa6b592-ac75-460d-a28a-bb17429d1eb2",
            "rel": "bookmark"
          }
        ],
        "metadata": {},
        "multiattach": false,
        "name": "resource1",
        "os-vol-host-attr:host": "az21.dc1#2",
        "os-vol-tenant-attr:tenant_id": "051375756c80d5eb2ff0c014498645fb",
        "replication_status": "disabled",
        "service_type": "EVS",
        "shareable": false,
        "size": 40,
        "status": "in-use",
        "updated_at": "2019-08-09T06:19:35.874737",
        "user_id": "75f26e17348643bfb7718578b04635c2",
        "volume_image_metadata": {
          "__description": "",
          "__image_cache_type": "Not_Cache",
          "__image_location": "192.149.46.200:5443:pcsimssouthchina:c6c153a6-dde8-4bac-8e40-3d7619436934",
          "__image_size": "911269888",
          "__image_source_type": "uds",
          "__imagetype": "gold",
          "__isregistered": "true",
          "__os_bit": "64",
          "__os_type": "Linux",
          "__os_version": "CentOS 7.3 64bit",
          "__platform": "CentOS",
          "__quick_start": "False",
          "__support_kvm": "true",
          "__support_xen": "true",
          "checksum": "d41d8cd98f00b204e9800998ecf8427e",
          "container_format": "bare",
          "disk_format": "zvhd2",
          "file_format": "zvhd2",
          "image_id": "c6c153a6-dde8-4bac-8e40-3d7619436934",
          "image_name": "test-hua-centos7.3-0725",
          "min_disk": "20",
          "min_ram": "0",
          "size": "0",
          "virtual_env_type": "FusionCompute"
        },
        "volume_type": "SAS"
      },
      "resource_id": "7fa6b592-ac75-460d-a28a-bb17429d1eb2",
      "resource_name": "resource1",
      "tags": [
        {
          "key": "key1",
          "value": "value1"
        },
        {
          "key": "key1",
          "value": "value2"
        }
      ]
    }
  ],
  "total_count": 1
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

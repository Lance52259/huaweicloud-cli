# ListVolumesInRecycle

This API is used to query details about all EVS disks in the recycle bin.

- Service: EVS (EVS)
- API Version: v2
- Request: `GET /v3/{{project_id}}/recycle-bin-volumes/detail`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --availability_zone
    optional    string    query    **Definition**
    The AZ information.
    You can call the [Querying All AZs](evs_04_2081.xml) API or refer to [Regions and Endpoints](https://console.huaweicloud.com/apiexplorer/#/endpoint) to obtain the AZ information.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --limit
    optional    integer    query    **Definition**
    The maximum number of query results that can be returned.
    **Constraints**
    N/A
    **Range**
    1–1000
    **Default Value**
    1000
  --name
    optional    string    query    **Definition**
    The disk name.
    You can call the [Querying Details About All EVS Disks](evs_04_2006.xml) API to obtain the disk name.
    **Constraints**
    It can contain a maximum of 64 characters.
    **Range**
    N/A
    **Default Value**
    N/A
  --offset
    optional    integer    query    **Definition**
    The offset in the pagination query.
    **Constraints**
    N/A
    **Range**
    The value is an integer greater than 0 but less than the total number of disks.
    **Default Value**
    0
  --service_type
    optional    string    query    **Definition**
    The service type.
    **Constraints**
    N/A
    **Range**
    - **EVS**
    - **DSS**
    **Default Value**
    N/A
  --status
    optional    string    query    **Definition**
    The disk status. For details, see "[EVS Disk Status](evs_04_0040.xml)".
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud EVS ListVolumesInRecycle --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EVS ListVolumesInRecycle --skeleton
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
    "limit": 1,
    "name": "value",
    "offset": 1,
    "service_type": "value",
    "status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud EVS ListVolumesInRecycle --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    **Definition**
    The total number of disks.
    **Range**
    N/A
  volumes.[N].id
    string    **Definition**
    The disk ID.
    **Range**
    N/A
  volumes.[N].name
    string    **Definition**
    The disk name.
    **Range**
    N/A
  volumes.[N].description
    string    **Definition**
    The disk description.
    **Range**
    N/A
  volumes.[N].status
    string    **Definition**
    The disk status. For details, see [EVS Disk Status](evs_04_0040.xml).
    **Range**
    N/A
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
  volumes.[N].multiattach
    boolean    **Definition**
    Whether the disk is shareable.
    **Range**
    - **true**: shared disk
    - **false**: non-shared disk
  volumes.[N].size
    integer    **Definition**
    The disk capacity, in GiB.
    **Range**
    N/A
  volumes.[N].metadata.{*}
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
  volumes.[N].bootable
    string    **Definition**
    Whether the disk is bootable.
    **Range**
    - **true**: The disk is bootable.
    - **false**: The disk is not bootable.
  volumes.[N].tags.{*}
    string    **Definition**
    The disk tags.
    **Range**
    N/A
  volumes.[N].availability_zone
    string    **Definition**
    The AZ to which the disk belongs.
    **Range**
    N/A
  volumes.[N].created_at
    string    **Definition**
    The time when the disk was created.
    **Range**
    Time format: UTC YYYY-MM-DDTHH:MM:SS.XXXXXX
  volumes.[N].service_type
    string    **Definition**
    The service to which the disk belongs.
    **Range**
    - **EVS**
    - **DSS**
  volumes.[N].updated_at
    string    **Definition**
    The time when the disk information was updated.
    **Range**
    Time format: UTC YYYY-MM-DDTHH:MM:SS.XXXXXX
  volumes.[N].volume_type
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
  volumes.[N].enterprise_project_id
    string    **Definition**
    The enterprise project ID.
    **Range**
    N/A
  volumes.[N].plan_delete_at
    string    **Definition**
    The time when a deleted disk will be permanently removed from the recycle bin.
    **Range**
    Time format: UTC YYYY-MM-DDTHH:MM:SS.XXXXXX
  volumes.[N].pre_deleted_at
    string    **Definition**
    The time when a disk was moved to the recycle bin.
    **Range**
    Time format: UTC YYYY-MM-DDTHH:MM:SS.XXXXXX
  volumes.[N].dedicated_storage_id
    string    **Definition**
    The ID of the dedicated storage pool housing the disk.
    **Range**
    N/A
  volumes.[N].dedicated_storage_name
    string    **Definition**
    The name of the dedicated storage pool housing the disk.
    **Range**
    N/A
  volumes.[N].volume_image_metadata.{*}
    object    **Definition**
    The metadata of the disk image.
    For details about the **volume_image_metadata** field, see [Querying Image Details (Native OpenStack API)](https://support.huaweicloud.com/en-us/api-ims/ims_03_0703.html).
    
    **Range**
    N/A
  volumes.[N].wwn
    string    **Definition**
    The disk's unique identifier.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "volumes": [
    {
      "availability_zone": "az1.dc1",
      "bootable": "false",
      "created_at": "2018-12-11T07:25:15.531000",
      "enterprise_project_id": "0",
      "id": "0482c74b-1f85-4bc9-868c-64caecc16b61",
      "metadata": {},
      "multiattach": false,
      "name": "test",
      "plan_delete_at": "2019-01-18T22:31:58.642000",
      "pre_deleted_at": "2019-01-11T22:31:58.642000",
      "service_type": "EVS",
      "size": 89,
      "status": "restorable",
      "tags": {},
      "updated_at": "2019-01-12T18:01:50.851000",
      "volume_image_metadata": {},
      "volume_type": "SATA"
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

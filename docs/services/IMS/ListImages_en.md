# ListImages

This API is used to query images using search criteria and to display the images in a list.

- Service: IMS (IMS)
- API Version: v2
- Request: `GET /v2/cloudimages`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Sdk-Date
    optional    string    header    Specifies the time when the request is sent. The time is in YYYYMMDD'T'HHMMSS'Z' format. The value is the current GMT time of the system.
  --__imagetype
    optional    string    query    Specifies the image type. The following types are supported:
    Public image: The value is gold.
    Private image: The value is private.
    Shared image: The value is shared.
    Market image: The value is market.
  --__isregistered
    optional    string    query    Specifies whether the image is available. The value can be true. The value is true for all extension APIs by default. Common users can query only the images for which the value of this parameter is true.
  --__os_bit
    optional    string    query    Specifies the OS architecture, 32 bit or 64 bit.
  --__os_type
    optional    string    query    Specifies the OS type. The value can be Linux, Windows, or Other.
  --__platform
    optional    string    query    Specifies the image OS type.
  --__support_diskintensive
    optional    string    query    Specifies whether the image supports disk-intensive ECSs. If the image supports disk-intensive ECSs, the value is true. Otherwise, this parameter is not required.
  --__support_highperformance
    optional    string    query    Specifies whether the image supports high-performance ECSs. If the image supports high-performance ECSs, the value is true. Otherwise, this parameter is not required.
  --__support_kvm
    optional    string    query    Specifies whether the image supports KVM. If yes, the value is true. Otherwise, this parameter is not required.
  --__support_kvm_gpu_type
    optional    string    query    Specifies whether the image supports GPU-accelerated ECSs on the KVM platform. If the image does not support GPU-accelerated ECSs on the KVM platform, this parameter is not required. This attribute cannot co-exist with __support_xen and __support_kvm.
  --__support_kvm_infiniband
    optional    string    query    Specifies whether the image supports ECSs with the InfiniBand NIC on the KVM platform. If yes, the value is true. Otherwise, this parameter is not required.This attribute cannot co-exist with __support_xen.
  --__support_largememory
    optional    string    query    Specifies whether the image supports disk-intensive ECSs. If the image supports disk-intensive ECSs, the value is true. Otherwise, this parameter is not required.
  --__support_xen
    optional    string    query    Specifies whether the image supports Xen. If yes, the value is true. Otherwise, this parameter is not required.
  --__support_xen_gpu_type
    optional    string    query    Specifies whether the image supports GPU-accelerated ECSs on the Xen platform. If the image does not support GPU-accelerated ECSs on the Xen platform, this parameter is not required. This attribute cannot co-exist with __support_xen and __support_kvm.
  --__support_xen_hana
    optional    string    query    Specifies whether the image supports HANA ECSs on the Xen platform. If yes, the value is true. Otherwise, this parameter is not required.This attribute cannot co-exist with __support_xen and __support_kvm.
  --architecture
    optional    string    query    Specifies the image architecture type. The value can be:
    x86
    arm
  --container_format
    optional    string    query    Specifies the container type.
  --created_at
    optional    string    query    Specifies the time when the image was created. Images can be queried by time. The value is in the format of Operator:UTC time.
    The following operators are supported:
    gt: greater than
    gte: greater than or equal to
    lt: less than
    lte: less than or equal to
    eq: equal to
    neq: not equal to
    The time format is yyyy-MM-ddThh:mm:ssZ or yyyy-MM-dd hh:mm:ss.
    For example, to query images created before Oct 28, 2018 10:00:00, set the value of created_at as follows:
    created_at=lt:2018-10-28T10:00:00Z
  --disk_format
    optional    string    query    Specifies the image format. The value can be vhd, raw, zvhd, iso, or qcow2. The default value is vhd.
  --enterprise_project_id
    optional    string    query    Specifies the enterprise project that the image belongs to.
    If the value is 0 or left blank, the image belongs to the default enterprise project.
    If the value is a UUID, the image belongs to the enterprise project corresponding to the UUID.
    For more information about enterprise projects, see Enterprise Center.
  --flavor_id
    optional    string    query    Specifies the ECS flavor ID used to filter out available public images.
    Note:
    You can specify only one flavor ID.
    You can specify only an ECS flavor ID and cannot specify a BMS flavor ID.
    To filter out public images supported by a BMS flavor, use the __support_s4l=true filter criterion. s4l indicates board_type of the BMS flavor physical.s4.large.
  --id
    optional    string    query    Specifies the image ID.
  --limit
    optional    integer    query    Specifies the number of images to be queried. The value is an integer and is 500 by default.
  --marker
    optional    string    query    Specifies the start number from which images are queried. The value is the image ID.
  --member_status
    optional    string    query    Specifies the member status. The value can be accepted, rejected, or pending. accepted: indicates that the shared image is accepted. rejected indicates that the image shared by others is rejected. pending indicates that the image shared by others needs to be confirmed. To use this parameter, set visibility to shared during the query.
  --min_disk
    optional    integer    query    Specifies the minimum disk space (GB) required for running the image. The value ranges from 40 GB to 255 GB.
  --min_ram
    optional    integer    query    Specifies the minimum memory size (MB) required for running the image. The parameter value depends on the ECS specifications. Generally, the value is 0.
  --name
    optional    string    query    Specifies the image name.
  --owner
    optional    string    query    Specifies the tenant to which the image belongs.
  --protected
    optional    boolean    query    Specifies whether the image is protected. The value can be true or false. Set it to true when you query public images. This parameter is optional when you query private images.
  --sort_dir
    optional    string    query    Specifies whether the query results are sorted in ascending or descending order. Its value can be desc (default) or asc. This parameter is used together with parameter sort_key. The default value is desc.
  --sort_key
    optional    string    query    Specifies the field for sorting the query results. The value can be an attribute of the image: name, container_format, disk_format, status, id, size, or created_at. The default value is created_at.
  --status
    optional    string    query    Specifies the image status. The value can be one of the following:
    queued: indicates that the image metadata has already been created, and it is ready for the image file to upload.
    saving: indicates that the image file is being uploaded to the backend storage.
    deleted: indicates that the image has been deleted.
    killed: indicates that an error occurs on the image uploading.
    active: indicates that the image is available for use.
  --tag
    optional    string    query    Specifies a tag added to an image. Tags can be used as a filter to query images.
  --updated_at
    optional    string    query    Specifies the time when the image was modified. Images can be queried by time. The value is in the format of Operator:UTC time.
    The following operators are supported:
    gt: greater than
    gte: greater than or equal to
    lt: less than
    lte: less than or equal to
    eq: equal to
    neq: not equal to
    The time format is yyyy-MM-ddThh:mm:ssZ or yyyy-MM-dd hh:mm:ss.
    For example, to query images updated before Oct 28, 2018 10:00:00, set the value of updated_at as follows:
    updated_at=lt:2018-10-28T10:00:00Z
  --virtual_env_type
    optional    string    query    Specifies the environment where the image is used. The value can be FusionCompute, Ironic, DataImage, or IsoImage.
    For an ECS image (system disk image), the value is FusionCompute.
    For a data disk image, the value is DataImage.
    For a BMS image, the value is Ironic.
    For an ISO image, the value is IsoImage.
  --visibility
    optional    string    query    Specifies whether the image is available to other tenants. Available values include:
    public: public image
    private: private image
    shared: shared image
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IMS ListImages --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IMS ListImages --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "__imagetype": "value",
    "__isregistered": "value",
    "__os_bit": "value",
    "__os_type": "value",
    "__platform": "value",
    "__support_diskintensive": "value",
    "__support_highperformance": "value",
    "__support_kvm": "value",
    "__support_kvm_gpu_type": "value",
    "__support_kvm_infiniband": "value",
    "__support_largememory": "value",
    "__support_xen": "value",
    "__support_xen_gpu_type": "value",
    "__support_xen_hana": "value",
    "architecture": "value",
    "container_format": "value",
    "created_at": "value",
    "disk_format": "value",
    "enterprise_project_id": "value",
    "flavor_id": "value",
    "id": "value",
    "limit": 1,
    "marker": "value",
    "member_status": "value",
    "min_disk": 1,
    "min_ram": 1,
    "name": "value",
    "owner": "value",
    "protected": true,
    "sort_dir": "value",
    "sort_key": "value",
    "status": "value",
    "tag": "value",
    "updated_at": "value",
    "virtual_env_type": "value",
    "visibility": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IMS ListImages --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  images.[N].__backup_id
    string    Specifies the backup ID. If the image is created from a backup, set the value to the backup ID. Otherwise, this parameter is not required.
  images.[N].__data_origin
    string    Specifies the image source. If the image is a public image, this parameter is left empty.
  images.[N].__description
    string    Provides supplementary information about the image. For detailed description, see Image Attributes.
  images.[N].__image_size
    string    Specifies the size (bytes) of the image file. The value must be greater than 0.
  images.[N].__image_source_type
    string    Specifies the backend storage of the image. Only UDS is supported currently.
  images.[N].__imagetype
    string    Specifies the image type. The following types are supported:
    Public image: The value is gold.
    Private image: The value is private.
    Shared image: The value is shared.
  images.[N].__isregistered
    string    Specifies whether the image has been registered. The value can be true or false.
  images.[N].__originalimagename
    string    Specifies the parent image ID. If the image is a public image or created from an image file, this value is left empty.
  images.[N].__os_bit
    string    Specifies the OS architecture, 32 bit or 64 bit.
  images.[N].__os_type
    string    Specifies the OS type. The value can be Linux, Windows, or Other.
  images.[N].__os_version
    string    Specifies the OS version.
  images.[N].__platform
    string    Specifies the image platform type. The value can be Windows, Ubuntu, RedHat, SUSE, CentOS, Debian, OpenSUSE, Oracle Linux, Fedora, Other, CoreOS, or EulerOS.
  images.[N].__productcode
    string    Specifies the product ID of a Marketplace image.
  images.[N].__support_diskintensive
    string    Specifies whether the image can be used to create disk-intensive ECSs. If the image supports disk-intensive ECSs, the value is true. Otherwise, this parameter is not required.
  images.[N].__support_highperformance
    string    Specifies whether the image can be used to create high-performance ECSs. If the image supports high-performance ECSs, the value is true. Otherwise, this parameter is not required.
  images.[N].__support_kvm
    string    Specifies whether the image supports KVM. If yes, the value is true. Otherwise, this parameter is not required.
  images.[N].__support_kvm_gpu_type
    string    Specifies whether the image supports GPU-accelerated ECSs on the KVM platform. See Table 3 for its value. If the image does not support GPU-accelerated ECSs on the KVM platform, this parameter is not required. This attribute cannot co-exist with __support_xen and __support_kvm.
  images.[N].__support_kvm_infiniband
    string    Specifies whether the image supports ECSs with the InfiniBand NIC on the KVM platform. If yes, the value is true. Otherwise, this parameter is not required. This attribute cannot co-exist with __support_xen.
  images.[N].__support_largememory
    string    Specifies whether the image can be used to create large-memory ECSs. If the image supports large-memory ECSs, the value is true. Otherwise, this parameter is not required.
  images.[N].__support_xen
    string    Specifies whether the image supports Xen. If yes, the value is true. Otherwise, this parameter is not required.
  images.[N].__support_xen_gpu_type
    string    Specifies whether the image supports GPU-accelerated ECSs on the Xen platform. See Table 2 for its value. If the image does not support GPU-accelerated ECSs on the Xen platform, this parameter is not required. This attribute cannot co-exist with __support_xen and __support_kvm.
  images.[N].__support_xen_hana
    string    Specifies whether the image supports HANA ECSs on the Xen platform. If yes, the value is true. Otherwise, this parameter is not required. This attribute cannot co-exist with __support_xen and __support_kvm.
  images.[N].__system_support_market
    boolean    Specifies whether the image can be published in Marketplace. true: The image can be published in Marketplace. false: The image cannot be published in Marketplace.
  images.[N].checksum
    string    This parameter is unavailable currently.
  images.[N].container_format
    string    Specifies the container type.
  images.[N].created_at
    string    Specifies the time when the image was created. The value is in UTC format.
  images.[N].disk_format
    string    Specifies the image format. The value can be vhd, zvhd, zvhd2, raw, iso, or qcow2. The default value is vhd.
  images.[N].enterprise_project_id
    string    Specifies the enterprise project that the image belongs to. If the value is 0 or left blank, the image belongs to the default enterprise project. If the value is a UUID, the image belongs to the enterprise project corresponding to the UUID.
  images.[N].file
    string    Specifies the URL for uploading and downloading the image file.
  images.[N].id
    string    Specifies the image ID.
  images.[N].min_disk
    integer    Specifies the minimum disk space (GB) required for running the image. The value ranges from 40 GB to 255 GB.
  images.[N].min_ram
    integer    Specifies the minimum memory size (MB) required for running the image. The parameter value depends on the ECS specifications. The default value is 0.
  images.[N].name
    string    Specifies the image name.
  images.[N].owner
    string    Specifies the tenant to which the image belongs.
  images.[N].protected
    boolean    Specifies whether the image is protected. A protected image cannot be deleted. The value can be true or false.
  images.[N].schema
    string    Specifies the image schema.
  images.[N].self
    string    Specifies the image URL.
  images.[N].size
    integer    This parameter is unavailable currently.
  images.[N].status
    string    Specifies the image status. The value can be one of the following:
    queued: indicates that the image metadata has already been created, and it is ready for the image file to upload.
    saving: indicates that the image file is being uploaded to the backend storage.
    deleted: indicates that the image has been deleted.
    killed: indicates that an error occurs on the image uploading.
    active: indicates that the image is available for use.
  images.[N].tags.[N]
    array<string>    Specifies tags of the image, through which you can manage private images in your own way. You can use the image tag API to add different tags to each image and filter images by tag.
  images.[N].updated_at
    string    Specifies the time when the image was updated. The value is in UTC format.
  images.[N].virtual_env_type
    string    Specifies the environment where the image is used. The value can be FusionCompute, Ironic, DataImage, or IsoImage.
    For an ECS image (system disk image), the value is FusionCompute.
    For a data disk image, the value is DataImage.
    For a BMS image, the value is Ironic.
    For an ISO image, the value is IsoImage.
  images.[N].virtual_size
    integer    This parameter is unavailable currently.
  images.[N].visibility
    string    Specifies whether the image is available to other tenants. The value can be one of the following: private: private image. public: public image. shared: shared image
  images.[N].__support_fc_inject
    string    Specifies whether the image supports password/private key injection using Cloud-Init.
    If the value is set to true, password/private key injection using Cloud-Init is not supported.
  images.[N].hw_firmware_type
    string    Specifies the ECS boot mode. The following values are supported:
    bios indicates the BIOS boot mode. This value will be used by fault if this parameter does not exist in the response.
    uefi indicates the UEFI boot mode.
  images.[N].max_ram
    string    Specifies the maximum memory (MB) of the image. The parameter value depends on the ECS specifications and is not configured by default.
  images.[N].__system__cmkid
    string    Specifies the ID of the key used to encrypt the image.
  images.[N].__os_feature_list
    string    Specifies additional attributes of the image. The value is a list (in JSON format) of advanced features supported by the image.
  images.[N].__account_code
    string    Specifies the charging identifier for the image.
  images.[N].hw_vif_multiqueue_enabled
    string    Specifies whether the image supports NIC multi-queue. The value can be true or false.
  images.[N].__is_offshelved
    string    Specifies whether the Marketplace image has been disabled. true: The image has been disabled. false: The image has not been disabled.
  images.[N].__lazyloading
    string    Specifies whether the image supports lazy loading. The value can be true, false, True, or False.
  images.[N].__root_origin
    string    Specifies that the image is created from an external image file. Value: file
  images.[N].__sequence_num
    string    Specifies the ECS system disk slot number corresponding to the image. This parameter is unavailable currently.
  images.[N].active_at
    string    Specifies the time when the image status became active.
  images.[N].__support_arm
    string    Specifies whether the image uses the ARM architecture. The value can be true or false.
  images.[N].__support_agent_list
    string    Specifies the agents configured for the image.
     hss: The Host Security Service (HSS) agent is configured for the image.
     ces: The host monitoring agent is configured for the image.
    Example value:
    "__support_agent_list":
    "hss,ces"
    NOTE
    If the response does not contain this field, the HSS and host monitoring agents are not configured for the image.
  images.[N].__image_displayname
    string    image displayname.
  images.[N].__support_amd
    string    Specifies whether the image uses AMD's x86 architecture. The value can be true or false.
  images.[N].__support_kvm_hi1822_hisriov
    string    Specifies whether the image supports SRIOV Passthrough. If the image supports SRIOV Passthrough, the value is true. Otherwise, this parameter is not required.
  images.[N].__support_kvm_hi1822_hivirtionet
    string    Specifies whether the image supports Virtio-net Passthrough. If the image supports Virtio-net Passthrough, the value is true. Otherwise, this parameter is not required.
  images.[N].os_shutdown_timeout
    string    Specifies the timeout duration for a graceful shutdown. The value is an integer ranging from 60 to 300, in seconds. The default value is 60.
    After a graceful shutdown times out, a forced shutdown will be triggered to prevent a cloud server from staying in a shutdown state for a long time.
    Your cloud server may keep staying in a graceful shutdown state due to running software or unsaved work when you stop the server. This will trigger a forced shutdown.
    You can set this parameter to a larger value to provide a longer graceful shutdown timeout duration.
    This parameter only applies to ECSs and does not apply to BMSs.
  page_info.next_marker
    string    Specifies a marker for querying the next page.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "images": [
    {
      "__image_source_type": "uds",
      "__imagetype": "gold",
      "__isregistered": "true",
      "__lazyloading": "true",
      "__os_bit": "64",
      "__os_type": "Linux",
      "__os_version": "CentOS 7.3 64bit",
      "__platform": "CentOS",
      "__support_fc_inject": "true",
      "__support_kvm_fpga_type": "VU9P",
      "checksum": "d41d8cd98f00b204e9800998ecf8427e",
      "container_format": "bare",
      "created_at": "2018-09-06T14:03:27Z",
      "disk_format": "zvhd2",
      "file": "/v2/images/bc6bed6e-ba3a-4447-afcc-449174a3eb52/file",
      "id": "bc6bed6e-ba3a-4447-afcc-449174a3eb52",
      "min_disk": 100,
      "min_ram": 2048,
      "name": "CentOS 7.3 64bit vivado",
      "owner": "1bed856811654c1cb661a6ca845ebc77",
      "protected": true,
      "schema": "/v2/schemas/image",
      "self": "/v2/images/bc6bed6e-ba3a-4447-afcc-449174a3eb52",
      "size": 0,
      "status": "active",
      "tags": [],
      "updated_at": "2018-09-06T15:17:33Z",
      "virtual_env_type": "FusionCompute",
      "virtual_size": null,
      "visibility": "public"
    },
    {
      "__image_source_type": "uds",
      "__imagetype": "gold",
      "__isregistered": "true",
      "__lazyloading": "true",
      "__os_bit": "64",
      "__os_type": "Linux",
      "__os_version": "CentOS 7.3 64bit",
      "__platform": "CentOS",
      "__support_kvm_fpga_type": "VU9P_COMMON",
      "checksum": "d41d8cd98f00b204e9800998ecf8427e",
      "container_format": "bare",
      "created_at": "2018-09-06T14:03:05Z",
      "disk_format": "zvhd2",
      "file": "/v2/images/0328c25e-c840-4496-81ac-c4e01b214b1f/file",
      "id": "0328c25e-c840-4496-81ac-c4e01b214b1f",
      "min_disk": 100,
      "min_ram": 2048,
      "name": "CentOS 7.3 64bit with sdx",
      "owner": "1bed856811654c1cb661a6ca845ebc77",
      "protected": true,
      "schema": "/v2/schemas/image",
      "self": "/v2/images/0328c25e-c840-4496-81ac-c4e01b214b1f",
      "size": 0,
      "status": "active",
      "tags": [],
      "updated_at": "2018-09-25T14:27:40Z",
      "virtual_env_type": "FusionCompute",
      "virtual_size": null,
      "visibility": "public"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# GlanceShowImage

This API is used to query details about a public or private image.

- Service: IMS (IMS)
- API Version: v2
- Request: `GET /v2/images/{{image_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --image_id
    required    string    path    Specifies the image ID.
```

## Examples

```bash
hcloud IMS GlanceShowImage --cli-profile=profileName --image_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  __backup_id
    string    Specifies the backup ID. To create an image using a backup, set the value to the backup ID. Otherwise, this value is left empty.
  __data_origin
    string    Specifies the image source. If the image is a public image, this parameter is left empty.
  __description
    string    Specifies the image description.
  __image_size
    string    Specifies the size (bytes) of the image file. The value is greater than 0.
  __image_source_type
    string    Specifies the backend storage of the image. Only UDS is supported currently.
  __imagetype
    string    Specifies the image type. The following types are supported: Public image: The value is gold. Private image: The value is private. Shared image: The value is shared.
  __isregistered
    string    Specifies whether the image has been registered. The value can be true or false.
  __originalimagename
    string    Specifies the parent image ID. If the image is a public image or created from an image file, this value is left empty.
  __os_bit
    string    Specifies the OS architecture, 32 bit or 64 bit.
  __os_type
    string    Specifies the OS type. The value can be Linux, Windows, or Other.
  __os_version
    string    Specifies the OS version.
  __platform
    string    Specifies the image platform type. The value can be Windows, Ubuntu, RedHat, SUSE, CentOS, Debian, OpenSUSE, Oracle Linux, Fedora, Other, CoreOS, or EulerOS.
  __productcode
    string    Specifies the product ID of a Marketplace image.
  __support_diskintensive
    string    Specifies whether the image supports disk-intensive ECSs. If the image supports disk-intensive ECSs, the value is true. Otherwise, this parameter is not required.
  __support_highperformance
    string    Specifies whether the image supports high-performance ECSs. If the image supports high-performance ECSs, the value is true. Otherwise, this parameter is not required.
  __support_kvm
    string    Specifies whether the image supports KVM. If yes, the value is true. Otherwise, this parameter is not required.
  __support_kvm_gpu_type
    string    Specifies whether the image supports GPU-accelerated ECSs on the KVM platform. If the image does not support GPU-accelerated ECSs on the KVM platform, this parameter is not required. This attribute cannot co-exist with __support_xen and __support_kvm.
  __support_kvm_infiniband
    string    Specifies whether the image supports ECSs with the InfiniBand NIC on the KVM platform. If yes, the value is true. Otherwise, this parameter is not required. This attribute cannot co-exist with __support_xen.
  __support_largememory
    string    Specifies whether the image supports large-memory ECSs. If the image supports large-memory ECSs, the value is true. Otherwise, this parameter is not required.
  __support_xen
    string    Specifies whether the image supports Xen. If yes, the value is true. Otherwise, this parameter is not required.
  __support_xen_gpu_type
    string    Specifies whether the image supports GPU-accelerated ECSs on the Xen platform. If the image does not support GPU-accelerated ECSs on the Xen platform, this parameter is not required. This parameter cannot co-exist with __support_xen and __support_kvm.
  __support_xen_hana
    string    Specifies whether the image supports HANA ECSs on the Xen platform. If yes, the value is true. Otherwise, this parameter is not required. This attribute cannot co-exist with __support_xen and __support_kvm.
  checksum
    string    This parameter is unavailable currently.
  container_format
    string    Specifies the container type.
  created_at
    string    Specifies the time when the image was created. The value is in UTC format.
  disk_format
    string    Specifies the image format. The value can be vhd, raw, zvhd, or qcow2. The default value is vhd.
  file
    string    Specifies the URL for uploading and downloading the image file.
  id
    string    Specifies the image ID.
  min_disk
    integer    Specifies the minimum disk space (GB) required for running the image. The value ranges from 40 GB to 255 GB.
  min_ram
    integer    Specifies the minimum memory size (MB) required for running the image. The parameter value depends on the ECS specifications. Generally, the value is 0.
  name
    string    Specifies the image name.
  owner
    string    Specifies the tenant to which the image belongs.
  protected
    boolean    Specifies whether the image is protected. A protected image cannot be deleted. The value can be true or false.
  schema
    string    Specifies the image schema.
  self
    string    Specifies the image URL.
  size
    integer    This parameter is unavailable currently.
  status
    string    Specifies the image status. The value can be one of the following:
    queued: indicates that the image metadata has already been created, and it is ready for the image file to upload.
    saving: indicates that the image file is being uploaded to the backend storage.
    deleted: indicates that the image has been deleted.
    killed: indicates that an error occurs on the image uploading.
    active: indicates that the image is available for use.
  tags.[N]
    array<string>    Specifies tags of the image, through which you can manage private images in your own way. You can use the image tag API to add different tags to each image and filter images by tag.
  updated_at
    string    Specifies the time when the image was updated. The value is in UTC format.
  virtual_env_type
    string    Specifies the environment where the image is used. The value can be FusionCompute, Ironic, DataImage, or IsoImage.
    For an ECS image (system disk image), the value is FusionCompute.
    For a data disk image, the value is DataImage.
    For a BMS image, the value is Ironic.
    For an ISO image, the value is IsoImage.
  virtual_size
    integer    This parameter is unavailable currently.
  visibility
    string    Specifies whether the image is available to other tenants. Available values include: private: private image. public: public image. shared: shared image
  __support_fc_inject
    string    Specifies whether the image supports password/private key injection using Cloud-Init. The parameter value can be true or false. If the value is set to true, password/private key injection using Cloud-Init is not supported.
  enterprise_project_id
    string    Specifies the enterprise project that the image belongs to.
    If the value is 0 or left blank, the image belongs to the default enterprise project.
    If the value is a UUID, the image belongs to the enterprise project corresponding to the UUID.
    For more information about enterprise projects and how to obtain enterprise project IDs, see Enterprise Center.
  hw_firmware_type
    string    Specifies the ECS boot mode. Available values include:
    bios indicates the BIOS boot mode.
    uefi indicates the UEFI boot mode.
  __is_offshelved
    string    Specifies whether the Marketplace image has been disabled.
    true: The image has been disabled.
    false: The image has not been disabled.
  __lazyloading
    string    Specifies whether the image supports lazy loading. The value can be true, false, True, or False.
  __os_feature_list
    string    Specifies whether the image supports lazy loading. The value can be true, false, True, or False.
  __root_origin
    string    Specifies that the image is created from an external image file. Value: file
  __sequence_num
    string    This parameter is unavailable currently.
  __system__cmkid
    string    Specifies the ID of the key used to encrypt the image.
  active_at
    string    Specifies the time when the image status became active.
  hw_vif_multiqueue_enabled
    string    Specifies whether the image supports NIC multi-queue. The value can be true or false.
  max_ram
    string    Specifies the maximum memory (MB) of the image. You can set this parameter based on the ECS specifications. Generally, you do not need to set this parameter.
  __image_location
    string    Specifies the location where the image is stored.
  __is_config_init
    string    Specifies whether initial configuration is complete. The value can be true or false.
  __account_code
    string    Specifies the charging identifier for the image.
  __support_arm
    string    Specifies whether the image uses the ARM architecture. The value can be true or false.
  __support_agent_list
    string    Specifies the agents configured for the image.
     hss: The Host Security Service (HSS) agent is configured for the image.
     ces: The host monitoring agent is configured for the image.
    Example value:
    "__support_agent_list":
    "hss,ces"
    NOTE
    If the response does not contain this field, the HSS and host monitoring agents are not configured for the image.
  __support_amd
    string    Specifies whether the image uses AMD's x86 architecture. The value can be true or false.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "__image_source_type": "uds",
  "__imagetype": "gold",
  "__isregistered": "true",
  "__lazyloading": "true",
  "__os_bit": "64",
  "__os_type": "Linux",
  "__os_version": "CentOS 7.3 64bit",
  "__platform": "CentOS",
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
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# NovaCreateServers

This API is used to create a pay-per-use ECS.

This API does not support automatic rollback after creating an ECS failed. If automatic rollback is required, call the API POST /v1/{project_id}/cloudservers.

- Service: ECS (ECS)
- API Version: v2
- Request: `POST /v2.1/{{project_id}}/servers`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --OpenStack-API-Version
    optional    string    header    API with a microversion
  --server.flavorRef
    required    string    body    Specifies the flavor ID or URL.
    
    For example: c3.2xlarge
  --server.name
    required    string    body    Specifies the ECS name. The value contains 1 to 255 characters.
    
    NOTE:
    ECS hostnames comply with RFC952 and RFC1123 naming rules. It is recommended that you configure hostnames using digits, letters (case sensitive), and hyphens (-). Underscores (_) are converted into hyphens (-) by default.
  --os:scheduler_hints.build_near_host_ip
    optional    string    body    The function has not been supported, and this field is reserved.
  --os:scheduler_hints.cidr
    optional    string    body    The function has not been supported, and this field is reserved.
  --os:scheduler_hints.dedicated_host_id
    optional    string    body    Specifies the DeH ID.
    
    This parameter takes effect only when the value of tenancy is dedicated.
    
    If you do not specify this parameter, the system will automatically assign a DeH to you to deploy ECSs.
    
    The parameter value also takes effect for ECS query operations.
  --os:scheduler_hints.different_host.[N]
    optional    array<string>    body    The function has not been supported, and this field is reserved.
  --os:scheduler_hints.group
    optional    string    body    Specifies the anti-affinity group.
    
    The value is in UUID format.
    
    NOTE:
    Ensure that the ECS group uses the anti-affinity policy. You are not advised to use other policies.
  --os:scheduler_hints.same_host.[N]
    optional    array<string>    body    The function has not been supported, and this field is reserved.
  --os:scheduler_hints.tenancy
    optional    string    body    Specifies whether the ECS is created on a Dedicated Host (DeH) or in a shared pool (default).
    
    The value can be shared or dedicated.
    
    shared: indicates the shared pool.
    dedicated: indicates the DeH.
    The parameter value also takes effect for ECS query operations.
  --server.OS-DCF:diskConfig
    optional    string    body    Specifies the disk configuration mode. The value can be AUTO or MANUAL.
    
    MANUAL: indicates that the image space of the system disk cannot be expanded.
    AUTO: indicates that the image space of the system disk can be automatically expanded to a value same as that specified in flavor.
    This function is not supported.
  --server.adminPass
    optional    string    body    Specifies the initial login password of the administrator account for logging in to an ECS using password authentication. The Linux administrator is root, and the Windows administrator is Administrator.
  --server.auto_terminate_time
    optional    string    body    This parameter is not supported now and will be available soon.
    
    Specifies the time when resources will be automatically released.
    
    The value is in the format of "yyyy-MM-ddTHH:mm:ssZ" in UTC+0 and complies with ISO8601.
    
    If the value of second (ss) is not 00, the system automatically sets to the current value of minute (mm).
    
    The minimum release time is half an hour later than the current time.
    
    The maximum release time is three years later than the current time.
    
    For example, set the value to 2020-09-25T12:05:00Z.
  --server.availability_zone
    optional    string    body    Specifies the AZ of a specified ECS. This is an extended attribute.
    
    This parameter is mandatory when you create an ECS.
  --server.block_device_mapping_v2.[N].boot_index
    optional    string    body    Specifies whether it is a boot disk. 0 specifies a boot disk, and -1 specifies a non-boot disk.
    
    NOTE:
    If source_type of the volume device is volume, there must be one boot_index whose value is 0.
  --server.block_device_mapping_v2.[N].delete_on_termination
    optional    boolean    body    Specifies whether disks are deleted when an ECS is deleted. Its default value is false.
    
    true: When an ECS is deleted, its disks are deleted.
    false: When an ECS is deleted, its disks are not deleted.
  --server.block_device_mapping_v2.[N].destination_type
    optional    string    body    Specifies the target type of the disk device. Its value can only be volume.
    
    volume: indicates the volume type.
    local: indicates the local file, which has not been supported.
  --server.block_device_mapping_v2.[N].device_name
    optional    string    body    Specifies the disk device name.
    
    NOTE:
    This field has been discarded.
    
    The specified device_name does not take effect. The system generates a device name by default.
  --server.block_device_mapping_v2.[N].guest_format
    optional    string    body    Specifies the local file system format. Its value can be swap or ext4.
    
    This function is not supported.
  --server.block_device_mapping_v2.[N].source_type
    optional    string    body    Specifies the source type of the volume device. Its value can be volume, image, snapshot, or blank.
    
    If you use a volume to create an ECS, set source_type to volume. If you use an image to create an ECS, set source_type to image. If you use a snapshot to create an ECS, set source_type to snapshot. If you create an empty data volume, set source_type to blank.
    
    NOTE:
    If source_type is snapshot and boot_index is 0, the EVS disk of this snapshot must be the system disk.
  --server.block_device_mapping_v2.[N].uuid
    optional    string    body    If source_type is volume, the value of this parameter is the volume UUID.
    If source_type is snapshot, the value of this parameter is the snapshot UUID.
    If source_type is image, the value of this parameter is the image UUID.
  --server.block_device_mapping_v2.[N].volume_size
    optional    integer    body    Specifies the volume size. The value is an integer. This parameter is mandatory when source_type is set to image or blank, and destination_type is set to volume.
    
    Unit: GB
  --server.block_device_mapping_v2.[N].volume_type
    optional    string    body    Specifies the volume type. This parameter is recommended when source_type is set to image and destination_type is set to volume.
    For details, see [Disk Types](https://support.huaweicloud.com/intl/en-us/productdesc-evs/en-us_topic_0014580744.html).
  --server.config_drive
    optional    string    body    Specifies the config_drive disk to be attached to the ECS during the ECS creation for transferring information to the ECS. This is an extended attribute.
    
    This function is not supported.
  --server.description
    optional    string    body    Specifies the description of an ECS, which is a null string by default. This is an extended attribute.
    
    This parameter is supported in microversion 2.19 and later.
    
    Can contain a maximum of 85 characters.
    Cannot contain special characters, such as < and >.
  --server.imageRef
    optional    string    body    Specifies the ECS image ID or URL.
    
    Example image ID: 3b8d6fef-af77-42ab-b8b7-5a7f0f0af8f2
    Example image URL: http://glance.openstack.example.com/images/3b8d6fef-af77-42ab-b8b7-5a7f0f0af8f2
    If you use a specified disk as the system disk to create an ECS, this parameter is not required. If you do not use a disk to create an ECS, you must set a valid UUID. Otherwise, the API will return error code 400.
  --server.key_name
    optional    string    body    Specifies the name of a key pair. This parameter is an extended attribute.
  --server.max_count
    optional    integer    body    Specifies the maximum number of ECSs that can be created.
    
    The default value of max_count is the same as that of min_count.
    
    Note:
    
    The max_count value must be greater than or equal to the min_count value.
    If both min_count and max_count are specified, the number of ECSs that can be created depends on host resources. If host resources permit, you can create a maximum number of ECSs ranging from min_count to max_count values.
    NOTE:
    When you use a specified image to create ECSs, this parameter is available.
  --server.metadata.{*}
    optional    string    body    Specifies the ECS metadata.
    
    The key contains 1 to 255 characters.
    The value contains 0 to 255 characters.
  --server.min_count
    optional    integer    body    Specifies the minimum number of ECSs that can be created. This is an extended attribute.
    
    The default value is 1.
    
    NOTE:
    When you use a specified image to create ECSs, this parameter is available.
  --server.networks.[N].fixed_ip
    optional    string    body    Specifies the fixed IP address. Parameter port in the three network parameters (port, uuid, and fixed_ip) has the highest priority. If parameter fixed_ip is set, you must specify the UUID.
  --server.networks.[N].port
    optional    string    body    Specifies the network port UUID.
    
    This parameter must be set when the network UUID is not specified.
  --server.networks.[N].uuid
    optional    string    body    Specifies the network UUID.
    
    This parameter must be set when the network port is not specified.
  --server.return_reservation_id
    optional    boolean    body    Specifies whether the reservation IDs of the ECSs created in a batch are returned. This is an extended attribute. You can query the ECSs created this time based on the returned reservation IDs.
    
    true: The reservation IDs are returned.
    false: The ECS information is returned.
    NOTE:
    When you create ECSs in a batch, this parameter is available.
  --server.security_groups.[N].name
    optional    string    body    Specifies the security group name or UUID.
  --server.user_data
    optional    string    body    Specifies the user data to be injected to the ECS during the creation. Text and text files can be injected.
    NOTE:
    The content of user_data must be encoded with base64.
    The maximum size of the content to be injected (before encoding) is 32 KB.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ECS NovaCreateServers --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ECS NovaCreateServers --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "os:scheduler_hints": {
      "build_near_host_ip": "string",
      "cidr": "string",
      "dedicated_host_id": "string",
      "different_host": [
        {}
      ],
      "group": "string",
      "same_host": [
        {}
      ],
      "tenancy": "string"
    },
    "server": {
      "OS-DCF:diskConfig": "MANUAL",
      "adminPass": "1qazXSW@",
      "auto_terminate_time": "2020-01-19T03:30:52Z",
      "availability_zone": "az1.dc1",
      "block_device_mapping_v2": [
        {
          "boot_index": "0",
          "delete_on_termination": false,
          "destination_type": "volume",
          "device_name": "/dev/sda",
          "guest_format": "string",
          "source_type": "volume",
          "uuid": "b023fe17-11db-4efb-b800-78882a0e394b",
          "volume_size": 40,
          "volume_type": "SSD"
        }
      ],
      "config_drive": "string",
      "description": "test server",
      "flavorRef": "c1.2xlarge",
      "imageRef": "3b8d6fef-af77-42ab-b8b7-5a7f0f0af8f2",
      "key_name": "test",
      "max_count": 1,
      "metadata": {
        "{*}": "value"
      },
      "min_count": 1,
      "name": "test-server",
      "networks": [
        {
          "fixed_ip": "10.20.30.137",
          "port": "fd40e6f8-942d-4b4e-a7ae-465287b02a2c",
          "uuid": "fd40e6f8-942d-4b4e-a7ae-465287b02a2c"
        }
      ],
      "return_reservation_id": false,
      "security_groups": [
        {
          "name": "name_xx5_sg"
        }
      ],
      "user_data": "ICAgICAgDQoiQSBjbG91ZCBkb2VzIG5vdCBrbm93IHdoeSBpdCBtb"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ECS NovaCreateServers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  server.id
    string    Specifies the ECS ID in UUID format.
  server.links.[N].href
    string    Specifies the links of the corresponding resources.
  server.links.[N].rel
    string    self: A self link contains a versioned link to the resource. Use these links when the link is followed immediately.
    bookmark: A bookmark link provides a permanent link to a resource that is appropriate for long term storage.
    alternate: An alternate link can contain an alternate representation of the resource. For example, an OpenStack Compute image might have an alternate representation in the OpenStack Image service.
  server.security_groups.[N].name
    string    Specifies the security group name or UUID.
  server.OS-DCF:diskConfig
    string    Specifies the disk configuration mode.
    
    MANUAL: indicates that the image space of the system disk cannot be expanded.
    AUTO: indicates that the image space of the system disk can be automatically expanded to a value same as that specified in flavor.
  server.reservation_id
    string    Specifies a filtering criteria to query the created ECSs.
    NOTE:
    When you create ECSs in a batch, this parameter is available.
  server.adminPass
    string    Specifies the password of user Administrator for logging in to a Windows ECS.
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "server": {
    "OS-DCF:diskConfig": " MANUAL",
    "adminPass": "name_xx1",
    "id": "567c1557-0eca-422c-bfce-149d6b8f1bb8",
    "links": [
      {
        "href": "http://192.168.82.230:8774/v2/dc4059e8e7994f2498b514ca04cdaf44/servers/567c1557-0eca-422c-bfce-149d6b8f1bb8",
        "rel": "self"
      },
      {
        "href": "http://192.168.82.230:8774/dc4059e8e7994f2498b514ca04cdaf44/servers/567c1557-0eca-422c-bfce-149d6b8f1bb8",
        "rel": "bookmark"
      }
    ],
    "security_groups": [
      {
        "name": "name_xx5_sg"
      }
    ]
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

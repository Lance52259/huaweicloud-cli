# NovaShowServer

This API is used to query details about an ECS by ECS ID.

- Service: ECS (ECS)
- API Version: v2
- Request: `GET /v2.1/{{project_id}}/servers/{{server_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --OpenStack-API-Version
    optional    string    header    API with a microversion
  --server_id
    required    string    path    Specifies the ECS ID.
```

## Examples

```bash
hcloud ECS NovaShowServer --cli-profile=profileName --project_id=value --server_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  server.name
    string    Specifies the ECS name.
  server.id
    string    Specifies an ECS uniquely.
  server.status
    string    Specifies the ECS status.
    
    Options:
    
    ACTIVE, BUILD, DELETED, ERROR, HARD_REBOOT, MIGRATING, PAUSED, REBOOT, REBUILD, RESIZE, REVERT_RESIZE, SHUTOFF, SHELVED, SHELVED_OFFLOADED, SOFT_DELETED, SUSPENDED, and VERIFY_RESIZE
    For details, see [ECS Statuses](https://support.huaweicloud.com/intl/en-us/api-ecs/ecs_08_0002.html).
  server.created
    string    Specifies the time when the ECS was created. The time is in the format of '2019-05-22T07:48:53Z'.
  server.updated
    string    Specifies the time when the ECS was updated last time. The time is in the format of '2019-05-22T07:48:53Z'.
  server.flavor.id
    string    Specifies the ECS ID.
    
    This parameter is not supported in microversion 2.47 and later.
  server.flavor.links.[N].href
    string    Specifies the links of the corresponding resources.
  server.flavor.links.[N].rel
    string    self: A self link contains a versioned link to the resource. Use these links when the link is followed immediately.
    bookmark: A bookmark link provides a permanent link to a resource that is appropriate for long term storage.
    alternate: An alternate link can contain an alternate representation of the resource. For example, an OpenStack Compute image might have an alternate representation in the OpenStack Image service.
  server.flavor.vcpus
    integer    Specifies the number of vCPUs in the ECS flavor.
    
    This parameter is supported in microversion 2.47 and later.
  server.flavor.ram
    integer    Specifies the memory size (MB) in the ECS flavor.
    
    This parameter is supported in microversion 2.47 and later.
  server.flavor.disk
    integer    Specifies the system disk size in the ECS flavor. Value 0 indicates that the disk size is not limited.
    
    This parameter is supported in microversion 2.47 and later.
  server.flavor.ephemeral
    integer    Reserved
    
    This parameter is supported in microversion 2.47 and later.
  server.flavor.swap
    integer    Reserved
    
    This parameter is supported in microversion 2.47 and later.
  server.flavor.original_name
    string    Specifies the name of the ECS flavor.
    
    This parameter is supported in microversion 2.47 and later.
  server.flavor.extra_specs.{*}
    string    Extended flavor field
    
    This parameter is supported in microversion 2.47 and later.
  server.image.id
    string    Specifies the image ID.
  server.image.links.[N].href
    string    Specifies the links of the corresponding resources.
  server.image.links.[N].rel
    string    self: A self link contains a versioned link to the resource. Use these links when the link is followed immediately.
    bookmark: A bookmark link provides a permanent link to a resource that is appropriate for long term storage.
    alternate: An alternate link can contain an alternate representation of the resource. For example, an OpenStack Compute image might have an alternate representation in the OpenStack Image service.
  server.tenant_id
    string    Specifies the ID of the tenant to which the ECS belongs. The parameter value is the same as the project ID specified by project_id.
  server.key_name
    string    Specifies the SSH key name.
  server.user_id
    string    Specifies the ID of the user to which an ECS belongs.
  server.metadata.{*}
    string    Specifies the ECS metadata.
  server.hostId
    string    Specifies the host ID of the ECS.
  server.addresses.{*}.[N].addr
    string    Specifies the IP address.
  server.addresses.{*}.[N].version
    integer    Specifies the type of an IP address. The value of this parameter can be 4 or 6.
    
    4: The type of the IP address is IPv4.
    6: The type of the IP address is IPv6.
  server.addresses.{*}.[N].OS-EXT-IPS-MAC:mac_addr
    string    Specifies the MAC address. This is an extended attribute.
  server.addresses.{*}.[N].OS-EXT-IPS:type
    string    Specifies the IP address assignment mode. This is an extended attribute.
  server.security_groups.[N].name
    string    Specifies the security group name or UUID.
  server.links.[N].href
    string    Specifies the links of the corresponding resources.
  server.links.[N].rel
    string    self: A self link contains a versioned link to the resource. Use these links when the link is followed immediately.
    bookmark: A bookmark link provides a permanent link to a resource that is appropriate for long term storage.
    alternate: An alternate link can contain an alternate representation of the resource. For example, an OpenStack Compute image might have an alternate representation in the OpenStack Image service.
  server.OS-DCF:diskConfig
    string    Specifies the disk configuration mode. This is an extended attribute. This field is valid for the ECS started using an image.
    
    Options:
    
    AUTO: This API uses a single partition to build an ECS with the target disk size. The API automatically adjusts the file system to adapt to the entire partition.
    MANUAL: This API uses the partitioning scheme in the source image and the file system to build the ECS. If the target disk size is large, the API does not partition the remaining disk space.
  server.OS-EXT-AZ:availability_zone
    string    Specifies the AZ ID. This is an extended attribute.
  server.OS-EXT-SRV-ATTR:host
    string    Specifies the name of the host on which the ECS is deployed. This is an extended attribute.
  server.OS-EXT-SRV-ATTR:hypervisor_hostname
    string    Specifies the hostname of the hypervisor. This is an extended attribute.
  server.OS-EXT-SRV-ATTR:instance_name
    string    Specifies the ECS ID. This is an extended attribute.
  server.OS-EXT-STS:power_state
    integer    Specifies the ECS power status. This is an extended attribute.
    
    Options: 0, 1, 2, 3, and 4
    
    0: pending
    1: running
    2: paused
    3: shutdown
    4: crashed
  server.OS-EXT-STS:task_state
    string    Specifies the ECS task status. This is an extended attribute.
    
    SHOUTOFF, RESIZE, REBUILD, VERIFY_RESIZE, REVERT_RESIZE, PAUSED, MIGRATING, SUSPENDED, RESCUE, ERROR, DELETED,SOFT_DELETED,SHELVED,SHELVED_OFFLOADED
    
    For details about options, see [ECS Statuses](https://support.huaweicloud.com/intl/en-us/api-ecs/ecs_08_0002.html).
  server.OS-EXT-STS:vm_state
    string    Specifies the ECS status. This is an extended attribute.
    
    Options:
    
    ACTIVE, BUILDING, STOPPED, RESIZED, PAUSED, SUSPENDED, RESCUED, ERROR, DELETED, SOFT_DELETED, SHELVED, and SHELVED_OFFLOADED
    
    For details about options, see [ECS Statuses](https://support.huaweicloud.com/intl/en-us/api-ecs/ecs_08_0002.html).
  server.OS-SRV-USG:launched_at
    string    Specifies the time when the ECS was started. This is an extended attribute. The time is in the format of '2019-05-22T07:48:19.000000'.
  server.OS-SRV-USG:terminated_at
    string    Specifies the time when the ECS was deleted. This is an extended attribute.
    
    The time is in the format of "2019-05-22T07:48:19.000000".
  server.os-extended-volumes:volumes_attached.[N].id
    string    Specifies the EVS disk ID.
  server.os-extended-volumes:volumes_attached.[N].delete_on_termination
    boolean    Specifies whether to delete additional disks when deleting the ECS.
    
    By default, this parameter is set to False.
    
    This parameter is supported in microversion 2.3 and later.
  server.fault.code
    integer    Specifies the error code.
  server.fault.created
    string    Specifies the time when an error occurred.
  server.fault.message
    string    Describes an error.
  server.fault.details
    string    Specifies details about an error. This parameter is optional and is returned only when it is not empty.
  server.description
    string    Describes the ECS.
    
    This parameter is supported in microversion 2.19 and later.
  server.host_status
    string    Specifies the nova-compute status.
    
    UP: The nova-compute status is normal.
    UNKNOWN: The nova-compute status is unknown.
    DOWN: the nova-compute status is abnormal.
    MAINTENANCE: The nova-compute is in maintenance state.
    Empty string: There is no host information on the ECS.
    This parameter is supported in microversion 2.16 and later.
  server.OS-EXT-SRV-ATTR:hostname
    string    Specifies the name of the host accommodating the ECS.
    
    This parameter is supported in microversion 2.3 and later.
  server.OS-EXT-SRV-ATTR:reservation_id
    string    Specifies the reserved ECS ID if multiple ECSs are created in a batch.
    
    This parameter is supported in microversion 2.3 and later.
  server.OS-EXT-SRV-ATTR:launch_index
    integer    Specifies the sequence in which ECSs created in a batch start.
    
    This parameter is supported in microversion 2.3 and later.
  server.OS-EXT-SRV-ATTR:kernel_id
    string    Specifies the UUID of the kernel image if an AMI image is used. In other scenarios, leave this parameter blank.
    
    This parameter is supported in microversion 2.3 and later.
  server.OS-EXT-SRV-ATTR:ramdisk_id
    string    Specifies the UUID of the Ramdisk image if an AMI image is used. In other scenarios, leave this parameter blank.
    
    This parameter is supported in microversion 2.3 and later.
  server.OS-EXT-SRV-ATTR:root_device_name
    string    Specifies the device name of the ECS system disk.
    
    This parameter is supported in microversion 2.3 and later.
  server.OS-EXT-SRV-ATTR:user_data
    string    Specifies the user data specified during ECS creation.
    
    This parameter is supported in microversion 2.3 and later.
  server.tags.[N]
    array<string>    Specifies ECS tags.
    
    This parameter is supported in microversion 2.26 and later. If the microversion is not used for query, the response does not contain the tags field.
    
    Tag functions have been upgraded on the public cloud. After the upgrade, the tag values returned by the system comply with the following rules:
    The key and value of a tag are connected using an equal sign (=), for example, key=value.
    If the value is empty, only the key is returned.
  server.locked
    boolean    Specifies the ECS lock status, which is True when the ECS is locked and False when the ECS is unlocked.
    
    This parameter is supported in microversion 2.9 and later.
  server.accessIPv4
    string    Reserved
  server.accessIPv6
    string    Reserved
  server.config_drive
    string    Reserved
  server.progress
    integer    Reserved
  server.os:scheduler_hints.tenancy.[N]
    array<string>    Creates ECSs on a dedicated or shared host.
    
    The value of this parameter can be dedicated or shared.
  server.os:scheduler_hints.dedicated_host_id.[N]
    array<string>    Specifies the DeH ID.
    
    This parameter takes effect only when tenancy is set to dedicated.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "server": {
    "addresses": {
      "68269e6e-4a27-441b-8029-35373ad50bd9": [
        {
          "addr": "192.168.0.3",
          "version": 4
        }
      ]
    },
    "created": "2012-08-20T21:11:09Z",
    "flavor": {
      "id": "1",
      "links": [
        {
          "href": "http://openstack.example.com/openstack/flavors/1",
          "rel": "bookmark"
        }
      ]
    },
    "hostId": "65201c14a29663e06d0748e561207d998b343e1d164bfa0aafa9c45d",
    "id": "893c7791-f1df-4c3d-8383-3caae9656c62",
    "image": "",
    "links": [
      {
        "href": "http://openstack.example.com/v2/openstack/servers/893c7791-f1df-4c3d-8383-3caae9656c62",
        "rel": "self"
      },
      {
        "href": "http://openstack.example.com/openstack/servers/893c7791-f1df-4c3d-8383-3caae9656c62",
        "rel": "bookmark"
      }
    ],
    "metadata": {},
    "name": "new-server-test",
    "progress": 0,
    "status": "ACTIVE",
    "tenant_id": "openstack",
    "updated": "2012-08-20T21:11:09Z",
    "user_id": "fake"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

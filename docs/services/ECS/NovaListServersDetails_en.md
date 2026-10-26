# NovaListServersDetails

This API is used to query details about ECSs.

- Service: ECS (ECS)
- API Version: v2
- Request: `GET /v2.1/{{project_id}}/servers/detail`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --OpenStack-API-Version
    optional    string    header    API with a microversion
  --changes-since
    optional    string    query    Specifies the timestamp of the last ECS status update, which is used to filter out the ECSs with statuses updated later than the timestamp. The format must comply with ISO 8601 in the format of CCYY-MM-DDThh:mm:ss+/-hh:mm, for example, 2018-01-17T03:03:32Z.
  --flavor
    optional    string    query    Specifies the ECS flavor ID, which is fuzzy matched.
  --image
    optional    string    query    Specifies the image ID.
    
    When image is used as a filter criterion, other filter criteria and paging criteria are not supported. If both the image and other filter criteria are specified, the image filter criterion is used. If the query criteria do not contain the image filter criterion, API functions are not restricted.
  --ip
    optional    string    query    Indicates the filtering result for IPv4 addresses, which are fuzzy matched.
  --limit
    optional    integer    query    Specifies the upper limit on the number of returned results.
     Each page contains 25 ECSs by default, and a maximum of 1000 ECSs are returned. For large volumes of data, you are advised to set the value to 100.
  --marker
    optional    string    query    Specifies the ECS ID to which the marker points. The query will start from its next ID.
  --name
    optional    string    query    Specifies the ECS name, which is fuzzy matched.
  --not-tags
    optional    string    query    Queries ECSs with tags not containing the specified value. The value is the tag key.
  --reservation_id
    optional    string    query    Specifies the ID returned when ECSs are created in a batch. This parameter is used to query ECSs created in a batch.
  --sort_key
    optional    string    query    Sorts query results by ECS attribute. The default sorting order is the reverse order of created_at.
  --status
    optional    string    query    Specifies the ECS status.
    
    Options: ACTIVE， BUILD，DELETED，ERROR，HARD_REBOOT，MIGRATING，REBOOT，RESIZE，REVERT_RESIZE，SHELVED，SHELVED_OFFLOADED，SHUTOFF，UNKNOWN，VERIFY_RESIZE
    
    In microversion 2.37, the system will return an empty list for the status field out of the preceding options. In microversion 2.38 and later, the system will return error 400.
    
    For details, see [ECS Statuses](https://support.huaweicloud.com/intl/en-us/api-ecs/ecs_08_0002.html).
  --tags
    optional    string    query    Queries ECSs with tags containing the specified value.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ECS NovaListServersDetails --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ECS NovaListServersDetails --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "changes-since": "value",
    "flavor": "value",
    "image": "value",
    "ip": "value",
    "limit": 1,
    "marker": "value",
    "name": "value",
    "not-tags": "value",
    "reservation_id": "value",
    "sort_key": "value",
    "status": "value",
    "tags": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ECS NovaListServersDetails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  servers.[N].name
    string    Specifies the ECS name.
  servers.[N].id
    string    Specifies an ECS uniquely.
  servers.[N].status
    string    Specifies the ECS status.
    
    Options:
    
    ACTIVE, BUILD, DELETED, ERROR, HARD_REBOOT, MIGRATING, PAUSED, REBOOT, REBUILD, RESIZE, REVERT_RESIZE, SHUTOFF, SHELVED, SHELVED_OFFLOADED, SOFT_DELETED, SUSPENDED, and VERIFY_RESIZE
    For details, see [ECS Statuses](https://support.huaweicloud.com/intl/en-us/api-ecs/ecs_08_0002.html).
  servers.[N].created
    string    Specifies the time when the ECS was created. The time is in the format of '2019-05-22T07:48:53Z'.
  servers.[N].updated
    string    Specifies the time when the ECS was updated last time. The time is in the format of '2019-05-22T07:48:53Z'.
  servers.[N].flavor.id
    string    Specifies the ECS ID.
    
    This parameter is not supported in microversion 2.47 and later.
  servers.[N].flavor.links.[N].href
    string    Specifies the links of the corresponding resources.
  servers.[N].flavor.links.[N].rel
    string    self: A self link contains a versioned link to the resource. Use these links when the link is followed immediately.
    bookmark: A bookmark link provides a permanent link to a resource that is appropriate for long term storage.
    alternate: An alternate link can contain an alternate representation of the resource. For example, an OpenStack Compute image might have an alternate representation in the OpenStack Image service.
  servers.[N].flavor.vcpus
    integer    Specifies the number of vCPUs in the ECS flavor.
    
    This parameter is supported in microversion 2.47 and later.
  servers.[N].flavor.ram
    integer    Specifies the memory size (MB) in the ECS flavor.
    
    This parameter is supported in microversion 2.47 and later.
  servers.[N].flavor.disk
    integer    Specifies the system disk size in the ECS flavor. Value 0 indicates that the disk size is not limited.
    
    This parameter is supported in microversion 2.47 and later.
  servers.[N].flavor.ephemeral
    integer    Reserved
    
    This parameter is supported in microversion 2.47 and later.
  servers.[N].flavor.swap
    integer    Reserved
    
    This parameter is supported in microversion 2.47 and later.
  servers.[N].flavor.original_name
    string    Specifies the name of the ECS flavor.
    
    This parameter is supported in microversion 2.47 and later.
  servers.[N].flavor.extra_specs.{*}
    string    Extended flavor field
    
    This parameter is supported in microversion 2.47 and later.
  servers.[N].image.id
    string    Specifies the image ID.
  servers.[N].image.links.[N].href
    string    Specifies the links of the corresponding resources.
  servers.[N].image.links.[N].rel
    string    self: A self link contains a versioned link to the resource. Use these links when the link is followed immediately.
    bookmark: A bookmark link provides a permanent link to a resource that is appropriate for long term storage.
    alternate: An alternate link can contain an alternate representation of the resource. For example, an OpenStack Compute image might have an alternate representation in the OpenStack Image service.
  servers.[N].tenant_id
    string    Specifies the ID of the tenant to which the ECS belongs. The parameter value is the same as the project ID specified by project_id.
  servers.[N].key_name
    string    Specifies the SSH key name.
  servers.[N].user_id
    string    Specifies the ID of the user to which an ECS belongs.
  servers.[N].metadata.{*}
    string    Specifies the ECS metadata.
  servers.[N].hostId
    string    Specifies the host ID of the ECS.
  servers.[N].addresses.{*}.[N].addr
    string    Specifies the IP address.
  servers.[N].addresses.{*}.[N].version
    integer    Specifies the type of an IP address. The value of this parameter can be 4 or 6.
    
    4: The type of the IP address is IPv4.
    6: The type of the IP address is IPv6.
  servers.[N].addresses.{*}.[N].OS-EXT-IPS-MAC:mac_addr
    string    Specifies the MAC address. This is an extended attribute.
  servers.[N].addresses.{*}.[N].OS-EXT-IPS:type
    string    Specifies the IP address assignment mode. This is an extended attribute.
  servers.[N].security_groups.[N].name
    string    Specifies the security group name or UUID.
  servers.[N].links.[N].href
    string    Specifies the links of the corresponding resources.
  servers.[N].links.[N].rel
    string    self: A self link contains a versioned link to the resource. Use these links when the link is followed immediately.
    bookmark: A bookmark link provides a permanent link to a resource that is appropriate for long term storage.
    alternate: An alternate link can contain an alternate representation of the resource. For example, an OpenStack Compute image might have an alternate representation in the OpenStack Image service.
  servers.[N].OS-DCF:diskConfig
    string    Specifies the disk configuration mode. This is an extended attribute. This field is valid for the ECS started using an image.
    
    Options:
    
    AUTO: This API uses a single partition to build an ECS with the target disk size. The API automatically adjusts the file system to adapt to the entire partition.
    MANUAL: This API uses the partitioning scheme in the source image and the file system to build the ECS. If the target disk size is large, the API does not partition the remaining disk space.
  servers.[N].OS-EXT-AZ:availability_zone
    string    Specifies the AZ ID. This is an extended attribute.
  servers.[N].OS-EXT-SRV-ATTR:host
    string    Specifies the name of the host on which the ECS is deployed. This is an extended attribute.
  servers.[N].OS-EXT-SRV-ATTR:hypervisor_hostname
    string    Specifies the hostname of the hypervisor. This is an extended attribute.
  servers.[N].OS-EXT-SRV-ATTR:instance_name
    string    Specifies the ECS ID. This is an extended attribute.
  servers.[N].OS-EXT-STS:power_state
    integer    Specifies the ECS power status. This is an extended attribute.
    
    Options: 0, 1, 2, 3, and 4
    
    0: pending
    1: running
    2: paused
    3: shutdown
    4: crashed
  servers.[N].OS-EXT-STS:task_state
    string    Specifies the ECS task status. This is an extended attribute.
    
    SHOUTOFF, RESIZE, REBUILD, VERIFY_RESIZE, REVERT_RESIZE, PAUSED, MIGRATING, SUSPENDED, RESCUE, ERROR, DELETED,SOFT_DELETED,SHELVED,SHELVED_OFFLOADED
    
    For details about options, see [ECS Statuses](https://support.huaweicloud.com/intl/en-us/api-ecs/ecs_08_0002.html).
  servers.[N].OS-EXT-STS:vm_state
    string    Specifies the ECS status. This is an extended attribute.
    
    Options:
    
    ACTIVE, BUILDING, STOPPED, RESIZED, PAUSED, SUSPENDED, RESCUED, ERROR, DELETED, SOFT_DELETED, SHELVED, and SHELVED_OFFLOADED
    
    For details about options, see [ECS Statuses](https://support.huaweicloud.com/intl/en-us/api-ecs/ecs_08_0002.html).
  servers.[N].OS-SRV-USG:launched_at
    string    Specifies the time when the ECS was started. This is an extended attribute. The time is in the format of '2019-05-22T07:48:19.000000'.
  servers.[N].OS-SRV-USG:terminated_at
    string    Specifies the time when the ECS was deleted. This is an extended attribute.
    
    The time is in the format of "2019-05-22T07:48:19.000000".
  servers.[N].os-extended-volumes:volumes_attached.[N].id
    string    Specifies the EVS disk ID.
  servers.[N].os-extended-volumes:volumes_attached.[N].delete_on_termination
    boolean    Specifies whether to delete additional disks when deleting the ECS.
    
    By default, this parameter is set to False.
    
    This parameter is supported in microversion 2.3 and later.
  servers.[N].fault.code
    integer    Specifies the error code.
  servers.[N].fault.created
    string    Specifies the time when an error occurred.
  servers.[N].fault.message
    string    Describes an error.
  servers.[N].fault.details
    string    Specifies details about an error. This parameter is optional and is returned only when it is not empty.
  servers.[N].description
    string    Describes the ECS.
    
    This parameter is supported in microversion 2.19 and later.
  servers.[N].host_status
    string    Specifies the nova-compute status.
    
    UP: The nova-compute status is normal.
    UNKNOWN: The nova-compute status is unknown.
    DOWN: the nova-compute status is abnormal.
    MAINTENANCE: The nova-compute is in maintenance state.
    Empty string: There is no host information on the ECS.
    This parameter is supported in microversion 2.16 and later.
  servers.[N].OS-EXT-SRV-ATTR:hostname
    string    Specifies the name of the host accommodating the ECS.
    
    This parameter is supported in microversion 2.3 and later.
  servers.[N].OS-EXT-SRV-ATTR:reservation_id
    string    Specifies the reserved ECS ID if multiple ECSs are created in a batch.
    
    This parameter is supported in microversion 2.3 and later.
  servers.[N].OS-EXT-SRV-ATTR:launch_index
    integer    Specifies the sequence in which ECSs created in a batch start.
    
    This parameter is supported in microversion 2.3 and later.
  servers.[N].OS-EXT-SRV-ATTR:kernel_id
    string    Specifies the UUID of the kernel image if an AMI image is used. In other scenarios, leave this parameter blank.
    
    This parameter is supported in microversion 2.3 and later.
  servers.[N].OS-EXT-SRV-ATTR:ramdisk_id
    string    Specifies the UUID of the Ramdisk image if an AMI image is used. In other scenarios, leave this parameter blank.
    
    This parameter is supported in microversion 2.3 and later.
  servers.[N].OS-EXT-SRV-ATTR:root_device_name
    string    Specifies the device name of the ECS system disk.
    
    This parameter is supported in microversion 2.3 and later.
  servers.[N].OS-EXT-SRV-ATTR:user_data
    string    Specifies the user data specified during ECS creation.
    
    This parameter is supported in microversion 2.3 and later.
  servers.[N].tags.[N]
    array<string>    Specifies ECS tags.
    
    This parameter is supported in microversion 2.26 and later. If the microversion is not used for query, the response does not contain the tags field.
    
    Tag functions have been upgraded on the public cloud. After the upgrade, the tag values returned by the system comply with the following rules:
    The key and value of a tag are connected using an equal sign (=), for example, key=value.
    If the value is empty, only the key is returned.
  servers.[N].locked
    boolean    Specifies the ECS lock status, which is True when the ECS is locked and False when the ECS is unlocked.
    
    This parameter is supported in microversion 2.9 and later.
  servers.[N].accessIPv4
    string    Reserved
  servers.[N].accessIPv6
    string    Reserved
  servers.[N].config_drive
    string    Reserved
  servers.[N].progress
    integer    Reserved
  servers.[N].os:scheduler_hints.tenancy.[N]
    array<string>    Creates ECSs on a dedicated or shared host.
    
    The value of this parameter can be dedicated or shared.
  servers.[N].os:scheduler_hints.dedicated_host_id.[N]
    array<string>    Specifies the DeH ID.
    
    This parameter takes effect only when tenancy is set to dedicated.
  servers_links.[N].href
    string    Provides the corresponding shortcut link.
  servers_links.[N].rel
    string    Specifies the shortcut link marker name.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "servers": [
    {
      "addresses": {
        "68269e6e-4a27-441b-8029-35373ad50bd9": [
          {
            "addr": "192.168.0.3",
            "version": 4
          }
        ]
      },
      "created": "2012-09-07T16:56:37Z",
      "flavor": {
        "id": "1",
        "links": [
          {
            "href": "http://openstack.example.com/openstack/flavors/1",
            "rel": "bookmark"
          }
        ]
      },
      "hostId": "16d193736a5cfdb60c697ca27ad071d6126fa13baeb670fc9d10645e",
      "id": "05184ba3-00ba-4fbc-b7a2-03b62b884931",
      "image": "",
      "links": [
        {
          "href": "http://openstack.example.com/v2/openstack/servers/05184ba3-00ba-4fbc-b7a2-03b62b884931",
          "rel": "self"
        },
        {
          "href": "http://openstack.example.com/openstack/servers/05184ba3-00ba-4fbc-b7a2-03b62b884931",
          "rel": "bookmark"
        }
      ],
      "metadata": {},
      "name": "new-server-test",
      "progress": 0,
      "status": "ACTIVE",
      "tenant_id": "openstack",
      "updated": "2012-09-07T16:56:37Z",
      "user_id": "fake"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

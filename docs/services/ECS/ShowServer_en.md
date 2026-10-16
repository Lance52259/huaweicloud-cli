# ShowServer

This API is used to query details about an ECS.

The information can be queried includes the ECS billing mode and the ECS frozen status.

- Service: ECS (ECS)
- API Version: v2
- Request: `GET /v1/{{project_id}}/cloudservers/{{server_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --server_id
    required    string    path    Specifies the ECS ID.
```

## Examples

```bash
hcloud ECS ShowServer --cli-profile=profileName --project_id=value --server_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  server.capacity_reservation_id
    string    Specifies the capacity reservation ID.
  server.capacity_reservation_specification.id
    string    Specifies the ID of the target capacity reservation.
  server.capacity_reservation_specification.preference
    string    Specifies the private pool capacity option for instance startup.
  server.spod_id
    string    ID of the batch of ECSs provisioned by cabinet in the same resource pool.
  server.enclave_options.enabled
    boolean    -
  server.status
    string    Specifies the ECS status.
    
    Options:
    
    ACTIVE, BUILD, ERROR, HARD_REBOOT, MIGRATING, REBOOT, REBUILD, RESIZE, REVERT_RESIZE, SHUTOFF, VERIFY_RESIZE, and DELETED
    For details, see [ECS Statuses](https://support.huaweicloud.com/intl/en-us/api-ecs/ecs_08_0002.html).
  server.updated
    string    Specifies the time when the ECS was updated last time.
    
    The time is in the format of "2019-05-22T03:30:52Z".
  server.auto_terminate_time
    string    Specifies the time when an ECS is automatically released.
    
    NOTE:
    The parameter value is null for yearly/monthly ECSs.
  server.hostId
    string    Specifies the ID of the host where the ECS is deployed.
  server.OS-EXT-SRV-ATTR:host
    string    Specifies the name of the host on which the ECS is deployed.
  server.addresses.{*}.[N].version
    string    Specifies the IP address version.
    
    4: indicates IPv4.
    6: indicates IPv6.
  server.addresses.{*}.[N].primary
    boolean    Indicates whether the network adapter is the active network adapter.
    true: indicates that the NIC is the primary NIC.
    false: secondary NIC.
  server.addresses.{*}.[N].addr
    string    Specifies the IP address.
  server.addresses.{*}.[N].OS-EXT-IPS:type
    string    Specifies the IP address type.
    
    fixed: indicates the private IP address.
    floating: indicates the floating IP address.
  server.addresses.{*}.[N].OS-EXT-IPS-MAC:mac_addr
    string    Specifies the MAC address.
  server.addresses.{*}.[N].OS-EXT-IPS:port_id
    string    Specifies the port ID corresponding to the IP address.
  server.key_name
    string    Specifies the key pair that is used to authenticate an ECS.
  server.image.id
    string    Specifies the image ID.
  server.OS-EXT-STS:task_state
    string    Specifies the ECS task status. This is an extended attribute.
    For details, see [ECS Statuses](https://support.huaweicloud.com/intl/en-us/api-ecs/ecs_08_0002.html).
  server.OS-EXT-STS:vm_state
    string    Specifies the ECS task status. This is an extended attribute.
    For details, see [ECS Statuses](https://support.huaweicloud.com/intl/en-us/api-ecs/ecs_08_0002.html).
  server.OS-EXT-SRV-ATTR:instance_name
    string    Specifies the ECS alias. This is an extended attribute.
  server.OS-EXT-SRV-ATTR:hypervisor_hostname
    string    Specifies the name of the host on which the ECS is deployed. This is an extended attribute.
  server.flavor.id
    string    Specifies the ECS flavor ID.
  server.flavor.name
    string    Specifies the ECS flavor name.
  server.flavor.disk
    string    Specifies the system disk size in the ECS flavor. Value 0 indicates that the disk size is not limited.
    
    The field is invalid in this system.
  server.flavor.vcpus
    string    Specifies the number of vCPUs in the ECS flavor.
  server.flavor.ram
    string    Specifies the memory size (MB) in the ECS flavor.
  server.flavor.gpus.[N].name
    string    Specifies the name of the GPU device.
  server.flavor.gpus.[N].count
    integer    Specifies the number of the GPU device.
  server.flavor.gpus.[N].memory_mb
    integer    Specifies the memory size (MB) of the GPU device.
  server.flavor.asic_accelerators.[N].name
    string    Specifies the name of the ASIC device.
  server.flavor.asic_accelerators.[N].count
    integer    Specifies the number of the ASIC device.
  server.flavor.asic_accelerators.[N].memory_mb
    integer    Specifies the memory size (MB) of the ASIC device.
  server.id
    string    Specifies the ECS ID in UUID format.
  server.security_groups.[N].name
    string    Specifies the security group name or UUID.
  server.security_groups.[N].id
    string    Specifies the security group ID.
  server.OS-EXT-AZ:availability_zone
    string    Specifies the AZ of an ECS. This is an extended attribute.
  server.user_id
    string    Specifies the ID of the user for creating the ECS. The value is in UUID format.
  server.name
    string    Specifies the ECS name.
  server.created
    string    Specifies the time when the ECS was created.
    
    The time is in the format of "2019-05-22T03:19:19Z".
  server.tenant_id
    string    Specifies the ID of the tenant to which the ECS belongs, which is the project ID in UUID format.
  server.OS-DCF:diskConfig
    string    Specifies the disk configuration type. This is an extended attribute.
    
    Options:
    
    MANUAL: The image space is not expanded.
    AUTO: The image space of the system disk will be expanded to be as same as the flavor.
  server.accessIPv4
    string    Reserved
  server.accessIPv6
    string    Reserved
  server.fault
    object    Specifies the cause of the ECS fault
  server.progress
    integer    Specifies the ECS creation progress. The value ranges from 0 to 100.
  server.OS-EXT-STS:power_state
    integer    Specifies the power status of the ECS. This is an extended attribute.
    
    Options:
    
    0: NOSTATE
    1: RUNNING
    4: SHUTDOWN
  server.config_drive
    string    Specifies the configuration driver.
  server.metadata.{*}
    string    Specifies the ECS metadata.
    
    NOTE:
    Metadata includes system default fields and the fields set by users.
  server.OS-SRV-USG:launched_at
    string    Specifies the time when the ECS was started. The time is in the format of '2019-05-22T03:23:59.000000'.
  server.OS-SRV-USG:terminated_at
    string    Specifies the time when the ECS was deleted.
    
    The time is in the format of "2019-05-22T03:23:59.000000".
  server.os-extended-volumes:volumes_attached.[N].id
    string    Specifies the disk ID in UUID format.
  server.os-extended-volumes:volumes_attached.[N].delete_on_termination
    string    Specifies whether the disk is deleted with the ECS.
    
    true: indicates that the disk is deleted with the ECS.
    false: indicates that the disk is not deleted with the ECS.
    This parameter is supported in microversion 2.3 and later.
  server.os-extended-volumes:volumes_attached.[N].bootIndex
    string    Specifies the EVS disk boot sequence.
    
    0 indicates the system disk.
    Non-0 indicates a data disk.
  server.os-extended-volumes:volumes_attached.[N].device
    string    Specifies the drive letter of the EVS disk, which is the device name of the EVS disk.
  server.description
    string    Describes the ECS.
  server.host_status
    string    Specifies the status of the host accommodating the ECS.
    
    UP: The nova-compute status is normal.
    UNKNOWN: The nova-compute status is unknown.
    DOWN: the nova-compute status is abnormal.
    MAINTENANCE: The nova-compute is in maintenance state.
    Null: The ECS does not have host information.
  server.OS-EXT-SRV-ATTR:hostname
    string    Specifies the host name of the ECS.
  server.OS-EXT-SRV-ATTR:reservation_id
    string    Specifies the ID reserved for the ECSs to be created in a batch. You can use this ID to obtain all the ECSs created in the batch.
  server.OS-EXT-SRV-ATTR:launch_index
    integer    Specifies the sequence in which ECSs start if the ECSs are created in a batch. The value ranges from 0 to the number of ECSs created in the batch.
  server.OS-EXT-SRV-ATTR:kernel_id
    string    Specifies the UUID of the kernel image if an AMI image is used. In other scenarios, leave this parameter blank.
  server.OS-EXT-SRV-ATTR:ramdisk_id
    string    Specifies the UUID of the Ramdisk image if an AMI image is used. In other scenarios, leave this parameter blank.
  server.OS-EXT-SRV-ATTR:root_device_name
    string    Specifies the device name of the ECS system disk. For example, if the device type of the system disk is VDB, the value of this parameter is /dev/vda. If the device type of the system disk is SCSI, the value of this parameter is /dev/sda.
  server.OS-EXT-SRV-ATTR:user_data
    string    Specifies the user data (information after encoding) configured during ECS creation.
  server.locked
    boolean    Specifies whether an ECS is locked.
    
    true: The ECS is locked.
    false: The ECS is not locked.
  server.tags.[N]
    array<string>    Specifies ECS tags.
  server.os:scheduler_hints.group.[N]
    array<string>    Specifies an ECS group ID, which is in UUID format.
  server.os:scheduler_hints.tenancy.[N]
    array<string>    Creates ECSs on a dedicated or shared host.
    
    The value of this parameter can be dedicated or shared.
  server.os:scheduler_hints.dedicated_host_id.[N]
    array<string>    Specifies the dedicated host ID.
    
    NOTE:
    A DeH ID takes effect only when tenancy is set to dedicated.
  server.enterprise_project_id
    string    Specifies the ECS that is bound to an enterprise project.
    To obtain the ECSs bound to all enterprise projects of the user, set all_granted_eps.
  server.sys_tags.[N].key
    string    Specifies the system tag key.
  server.sys_tags.[N].value
    string    Specifies the system tag value.
  server.cpu_options.hw:cpu_threads
    integer    Specifies the number of CPU hyperthreads, which determines whether to enable CPU hyper-threading.
    
    Values: 1 and 2
    
    1: Disable hyper-threading.
    2: Enable hyper-threading.
    The value of this parameter is the hw:cpu_threads value in extra_specs of the flavor. Both hw:cpu_policy and hw:cpu_threads must exist in the target flavor and must be set to dedicated and 2, respectively.
  server.security_options.secure_boot_enabled
    boolean    Specifies the instance of security boot, which determines whether to enable secure boot
  server.security_options.tpm_enabled
    boolean    Specifies the instance of tpm security boot, which determines whether to enable tpm secure boot
  server.hypervisor.hypervisor_type
    string    Specifies a virtualization type.
  server.hypervisor.csd_hypervisor
    string    This is a reserved parameter.
  server.network_interfaces.[N].port_id
    string    Network card port ID
  server.network_interfaces.[N].primary
    boolean    Is it the primary network card
  server.network_interfaces.[N].ip_addresses.[N]
    array<string>    IPv4 address
  server.network_interfaces.[N].ipv6_addresses.[N]
    array<string>    IPv6 address
  server.network_interfaces.[N].subnet_id
    string    subnet id
  server.network_interfaces.[N].association.public_ip_address
    string    The eipId bound to the network card
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "server": {
    "OS-DCF:diskConfig": "AUTO",
    "OS-EXT-AZ:availability_zone": "cn-north-1c",
    "OS-EXT-SRV-ATTR:host": "pod01.cn-north-1c",
    "OS-EXT-SRV-ATTR:hostname": "ecs-test",
    "OS-EXT-SRV-ATTR:hypervisor_hostname": "nova022@36",
    "OS-EXT-SRV-ATTR:instance_name": "instance-0048a91b",
    "OS-EXT-SRV-ATTR:kernel_id": "",
    "OS-EXT-SRV-ATTR:launch_index": 0,
    "OS-EXT-SRV-ATTR:ramdisk_id": "",
    "OS-EXT-SRV-ATTR:reservation_id": "r-3zhpg60n",
    "OS-EXT-SRV-ATTR:root_device_name": "/dev/vda",
    "OS-EXT-SRV-ATTR:user_data": "IyEvYmluL2Jhc2gKZWNobyAncm9vdDokNiRMRDdOT2IkdjdxQTRseTEzMWREMlBVYkYzbE5VOWNJNy5sYmpqcUI0LnUzNk9BWmM3N1dqSFRuOXdTVU1qZXoxWXdtQXBvUHVSSFhWcTluR3BsdkVlcEtnNmY3ODEnIHwgY2hwYXNzd2QgLWU7",
    "OS-EXT-STS:power_state": 4,
    "OS-EXT-STS:task_state": null,
    "OS-EXT-STS:vm_state": "stopped",
    "OS-SRV-USG:launched_at": "2019-07-15T11:31:09.000000",
    "OS-SRV-USG:terminated_at": null,
    "accessIPv4": "",
    "accessIPv6": "",
    "addresses": {
      "140fd038-c4ae-4c32-ac07-34b525eb6b95": [
        {
          "OS-EXT-IPS-MAC:mac_addr": "fa:16:3e:09:31:dc",
          "OS-EXT-IPS:port_id": "4b5fe243-2f5f-4c68-9eb2-8af3a5368bea",
          "OS-EXT-IPS:type": "fixed",
          "addr": "192.168.0.219",
          "version": "4"
        }
      ]
    },
    "auto_terminate_time": "2021-01-12T23:34:02Z",
    "config_drive": "",
    "created": "2019-07-15T11:30:52Z",
    "description": "zbo-test",
    "enterprise_project_id": "0",
    "fault": null,
    "flavor": {
      "asic_accelerators": [],
      "disk": "0",
      "gpus": [],
      "id": "s3.xlarge.4",
      "name": "s3.xlarge.4",
      "ram": "16384",
      "vcpus": "4"
    },
    "hostId": "31397656d6b318d01431f60c481d8425dc58eb421d237a385ceb80ee",
    "host_status": "UP",
    "id": "0f58c8dc-4a78-42e6-9811-565679de8e9e",
    "image": {
      "id": "04c6329c-ad97-4b0e-be4d-2d8e2dce8427"
    },
    "key_name": null,
    "locked": false,
    "metadata": {
      "agency_name": "zbo-test-ecs",
      "cascaded.instance_extrainfo": "pcibridge:1",
      "charging_mode": "0",
      "image_name": "CentOS 7.5 64bit",
      "metering.image_id": "04c6329c-ad97-4b0e-be4d-2d8e2dce8427",
      "metering.imagetype": "gold",
      "metering.resourcespeccode": "s3.xlarge.4.linux",
      "metering.resourcetype": "1",
      "os_bit": "64",
      "os_type": "Linux",
      "vpc_id": "140fd038-c4ae-4c32-ac07-34b525eb6b95",
      "zbo": "test"
    },
    "name": "ecs-test",
    "os-extended-volumes:volumes_attached": [
      {
        "bootIndex": "0",
        "delete_on_termination": "true",
        "device": "/dev/vda",
        "id": "2f5b14ed-2889-4d92-aeab-f03771f827a5"
      }
    ],
    "os:scheduler_hints": {
      "group": [
        "be4204e7-0b04-4e14-9782-c5f574917fdf"
      ]
    },
    "progress": null,
    "security_groups": [
      {
        "name": "sg-1e22"
      }
    ],
    "status": "SHUTOFF",
    "sys_tags": [
      {
        "key": "_sys_enterprise_project_id",
        "value": "0"
      }
    ],
    "tags": [
      "test"
    ],
    "tenant_id": "743b4c0428d94531b9f2add666646666",
    "updated": "2019-08-13T01:21:02Z",
    "user_id": "05498fe56b8010d41f7fc01e280b6666"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

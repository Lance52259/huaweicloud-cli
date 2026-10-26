# ListRecycleBinServers

Querying the VM list in the recycle bin

- Service: ECS (ECS)
- API Version: v2
- Request: `GET /v1/{{project_id}}/recycle-bin/cloudservers`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --all_tenants
    optional    string    query    All tenants Administrator field
    1: VMs of all tenants are returned. 0: VMs of the current tenant are returned. If the value is 0, the query result is the same as that when this parameter is not set.
  --availability_zone
    optional    string    query    -
  --expect-fields
    optional    string    query    -
  --ip_address
    optional    string    query    -
  --limit
    optional    integer    query    -
  --marker
    optional    string    query    -
  --name
    optional    string    query    -
  --offset
    optional    string    query    -
  --tags
    optional    array<string>    query    -
  --tags_key
    optional    array<string>    query    -
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ECS ListRecycleBinServers --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ECS ListRecycleBinServers --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "all_tenants": "value",
    "availability_zone": "value",
    "expect-fields": "value",
    "ip_address": "value",
    "limit": 1,
    "marker": "value",
    "name": "value",
    "offset": "value",
    "tags": [
      "value1"
    ],
    "tags_key": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ECS ListRecycleBinServers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  servers.[N].capacity_reservation_id
    string    Specifies the capacity reservation ID.
  servers.[N].capacity_reservation_specification.id
    string    Specifies the ID of the target capacity reservation.
  servers.[N].capacity_reservation_specification.preference
    string    Specifies the private pool capacity option for instance startup.
  servers.[N].spod_id
    string    ID of the batch of ECSs provisioned by cabinet in the same resource pool.
  servers.[N].enclave_options.enabled
    boolean    -
  servers.[N].status
    string    Specifies the ECS status.
    
    Options:
    
    ACTIVE, BUILD, ERROR, HARD_REBOOT, MIGRATING, REBOOT, REBUILD, RESIZE, REVERT_RESIZE, SHUTOFF, VERIFY_RESIZE, and DELETED
    For details, see [ECS Statuses](https://support.huaweicloud.com/intl/en-us/api-ecs/ecs_08_0002.html).
  servers.[N].updated
    string    Specifies the time when the ECS was updated last time.
    
    The time is in the format of "2019-05-22T03:30:52Z".
  servers.[N].auto_terminate_time
    string    Specifies the time when an ECS is automatically released.
    
    NOTE:
    The parameter value is null for yearly/monthly ECSs.
  servers.[N].hostId
    string    Specifies the ID of the host where the ECS is deployed.
  servers.[N].OS-EXT-SRV-ATTR:host
    string    Specifies the name of the host on which the ECS is deployed.
  servers.[N].addresses.{*}.[N].version
    string    Specifies the IP address version.
    
    4: indicates IPv4.
    6: indicates IPv6.
  servers.[N].addresses.{*}.[N].primary
    boolean    Indicates whether the network adapter is the active network adapter.
    true: indicates that the NIC is the primary NIC.
    false: secondary NIC.
  servers.[N].addresses.{*}.[N].addr
    string    Specifies the IP address.
  servers.[N].addresses.{*}.[N].OS-EXT-IPS:type
    string    Specifies the IP address type.
    
    fixed: indicates the private IP address.
    floating: indicates the floating IP address.
  servers.[N].addresses.{*}.[N].OS-EXT-IPS-MAC:mac_addr
    string    Specifies the MAC address.
  servers.[N].addresses.{*}.[N].OS-EXT-IPS:port_id
    string    Specifies the port ID corresponding to the IP address.
  servers.[N].key_name
    string    Specifies the key pair that is used to authenticate an ECS.
  servers.[N].image.id
    string    Specifies the image ID.
  servers.[N].OS-EXT-STS:task_state
    string    Specifies the ECS task status. This is an extended attribute.
    For details, see [ECS Statuses](https://support.huaweicloud.com/intl/en-us/api-ecs/ecs_08_0002.html).
  servers.[N].OS-EXT-STS:vm_state
    string    Specifies the ECS task status. This is an extended attribute.
    For details, see [ECS Statuses](https://support.huaweicloud.com/intl/en-us/api-ecs/ecs_08_0002.html).
  servers.[N].OS-EXT-SRV-ATTR:instance_name
    string    Specifies the ECS alias. This is an extended attribute.
  servers.[N].OS-EXT-SRV-ATTR:hypervisor_hostname
    string    Specifies the name of the host on which the ECS is deployed. This is an extended attribute.
  servers.[N].flavor.id
    string    Specifies the ECS flavor ID.
  servers.[N].flavor.name
    string    Specifies the ECS flavor name.
  servers.[N].flavor.disk
    string    Specifies the system disk size in the ECS flavor. Value 0 indicates that the disk size is not limited.
    
    The field is invalid in this system.
  servers.[N].flavor.vcpus
    string    Specifies the number of vCPUs in the ECS flavor.
  servers.[N].flavor.ram
    string    Specifies the memory size (MB) in the ECS flavor.
  servers.[N].flavor.gpus.[N].name
    string    Specifies the name of the GPU device.
  servers.[N].flavor.gpus.[N].count
    integer    Specifies the number of the GPU device.
  servers.[N].flavor.gpus.[N].memory_mb
    integer    Specifies the memory size (MB) of the GPU device.
  servers.[N].flavor.asic_accelerators.[N].name
    string    Specifies the name of the ASIC device.
  servers.[N].flavor.asic_accelerators.[N].count
    integer    Specifies the number of the ASIC device.
  servers.[N].flavor.asic_accelerators.[N].memory_mb
    integer    Specifies the memory size (MB) of the ASIC device.
  servers.[N].id
    string    Specifies the ECS ID in UUID format.
  servers.[N].security_groups.[N].name
    string    Specifies the security group name or UUID.
  servers.[N].security_groups.[N].id
    string    Specifies the security group ID.
  servers.[N].OS-EXT-AZ:availability_zone
    string    Specifies the AZ of an ECS. This is an extended attribute.
  servers.[N].user_id
    string    Specifies the ID of the user for creating the ECS. The value is in UUID format.
  servers.[N].name
    string    Specifies the ECS name.
  servers.[N].created
    string    Specifies the time when the ECS was created.
    
    The time is in the format of "2019-05-22T03:19:19Z".
  servers.[N].tenant_id
    string    Specifies the ID of the tenant to which the ECS belongs, which is the project ID in UUID format.
  servers.[N].OS-DCF:diskConfig
    string    Specifies the disk configuration type. This is an extended attribute.
    
    Options:
    
    MANUAL: The image space is not expanded.
    AUTO: The image space of the system disk will be expanded to be as same as the flavor.
  servers.[N].accessIPv4
    string    Reserved
  servers.[N].accessIPv6
    string    Reserved
  servers.[N].fault
    object    Specifies the cause of the ECS fault
  servers.[N].progress
    integer    Specifies the ECS creation progress. The value ranges from 0 to 100.
  servers.[N].OS-EXT-STS:power_state
    integer    Specifies the power status of the ECS. This is an extended attribute.
    
    Options:
    
    0: NOSTATE
    1: RUNNING
    4: SHUTDOWN
  servers.[N].config_drive
    string    Specifies the configuration driver.
  servers.[N].metadata.{*}
    string    Specifies the ECS metadata.
    
    NOTE:
    Metadata includes system default fields and the fields set by users.
  servers.[N].OS-SRV-USG:launched_at
    string    Specifies the time when the ECS was started. The time is in the format of '2019-05-22T03:23:59.000000'.
  servers.[N].OS-SRV-USG:terminated_at
    string    Specifies the time when the ECS was deleted.
    
    The time is in the format of "2019-05-22T03:23:59.000000".
  servers.[N].os-extended-volumes:volumes_attached.[N].id
    string    Specifies the disk ID in UUID format.
  servers.[N].os-extended-volumes:volumes_attached.[N].delete_on_termination
    string    Specifies whether the disk is deleted with the ECS.
    
    true: indicates that the disk is deleted with the ECS.
    false: indicates that the disk is not deleted with the ECS.
    This parameter is supported in microversion 2.3 and later.
  servers.[N].os-extended-volumes:volumes_attached.[N].bootIndex
    string    Specifies the EVS disk boot sequence.
    
    0 indicates the system disk.
    Non-0 indicates a data disk.
  servers.[N].os-extended-volumes:volumes_attached.[N].device
    string    Specifies the drive letter of the EVS disk, which is the device name of the EVS disk.
  servers.[N].description
    string    Describes the ECS.
  servers.[N].host_status
    string    Specifies the status of the host accommodating the ECS.
    
    UP: The nova-compute status is normal.
    UNKNOWN: The nova-compute status is unknown.
    DOWN: the nova-compute status is abnormal.
    MAINTENANCE: The nova-compute is in maintenance state.
    Null: The ECS does not have host information.
  servers.[N].OS-EXT-SRV-ATTR:hostname
    string    Specifies the host name of the ECS.
  servers.[N].OS-EXT-SRV-ATTR:reservation_id
    string    Specifies the ID reserved for the ECSs to be created in a batch. You can use this ID to obtain all the ECSs created in the batch.
  servers.[N].OS-EXT-SRV-ATTR:launch_index
    integer    Specifies the sequence in which ECSs start if the ECSs are created in a batch. The value ranges from 0 to the number of ECSs created in the batch.
  servers.[N].OS-EXT-SRV-ATTR:kernel_id
    string    Specifies the UUID of the kernel image if an AMI image is used. In other scenarios, leave this parameter blank.
  servers.[N].OS-EXT-SRV-ATTR:ramdisk_id
    string    Specifies the UUID of the Ramdisk image if an AMI image is used. In other scenarios, leave this parameter blank.
  servers.[N].OS-EXT-SRV-ATTR:root_device_name
    string    Specifies the device name of the ECS system disk. For example, if the device type of the system disk is VDB, the value of this parameter is /dev/vda. If the device type of the system disk is SCSI, the value of this parameter is /dev/sda.
  servers.[N].OS-EXT-SRV-ATTR:user_data
    string    Specifies the user data (information after encoding) configured during ECS creation.
  servers.[N].locked
    boolean    Specifies whether an ECS is locked.
    
    true: The ECS is locked.
    false: The ECS is not locked.
  servers.[N].tags.[N]
    array<string>    Specifies ECS tags.
  servers.[N].os:scheduler_hints.group.[N]
    array<string>    Specifies an ECS group ID, which is in UUID format.
  servers.[N].os:scheduler_hints.tenancy.[N]
    array<string>    Creates ECSs on a dedicated or shared host.
    
    The value of this parameter can be dedicated or shared.
  servers.[N].os:scheduler_hints.dedicated_host_id.[N]
    array<string>    Specifies the dedicated host ID.
    
    NOTE:
    A DeH ID takes effect only when tenancy is set to dedicated.
  servers.[N].enterprise_project_id
    string    Specifies the ECS that is bound to an enterprise project.
    To obtain the ECSs bound to all enterprise projects of the user, set all_granted_eps.
  servers.[N].sys_tags.[N].key
    string    Specifies the system tag key.
  servers.[N].sys_tags.[N].value
    string    Specifies the system tag value.
  servers.[N].cpu_options.hw:cpu_threads
    integer    Specifies the number of CPU hyperthreads, which determines whether to enable CPU hyper-threading.
    
    Values: 1 and 2
    
    1: Disable hyper-threading.
    2: Enable hyper-threading.
    The value of this parameter is the hw:cpu_threads value in extra_specs of the flavor. Both hw:cpu_policy and hw:cpu_threads must exist in the target flavor and must be set to dedicated and 2, respectively.
  servers.[N].security_options.secure_boot_enabled
    boolean    Specifies the instance of security boot, which determines whether to enable secure boot
  servers.[N].security_options.tpm_enabled
    boolean    Specifies the instance of tpm security boot, which determines whether to enable tpm secure boot
  servers.[N].hypervisor.hypervisor_type
    string    Specifies a virtualization type.
  servers.[N].hypervisor.csd_hypervisor
    string    This is a reserved parameter.
  servers.[N].network_interfaces.[N].port_id
    string    Network card port ID
  servers.[N].network_interfaces.[N].primary
    boolean    Is it the primary network card
  servers.[N].network_interfaces.[N].ip_addresses.[N]
    array<string>    IPv4 address
  servers.[N].network_interfaces.[N].ipv6_addresses.[N]
    array<string>    IPv6 address
  servers.[N].network_interfaces.[N].subnet_id
    string    subnet id
  servers.[N].network_interfaces.[N].association.public_ip_address
    string    The eipId bound to the network card
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "servers": [
    "string"
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

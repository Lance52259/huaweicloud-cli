# ListServersDetails

This API is used to query ECSs according to search criteria and details about the ECSs.

The information can be queried includes ECS billing modes and ECS frozen statuses.

- Service: ECS (ECS)
- API Version: v2
- Request: `GET /v1/{{project_id}}/cloudservers/detail`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enterprise_project_id
    optional    string    query    Specifies the ECS that is bound to an enterprise project.
    
    To obtain the ECSs bound to all enterprise projects of the user, set all_granted_eps.
  --flavor
    optional    string    query    Specifies the flavor ID. For details about the published flavors, see ECS Types in Elastic Cloud Server User Guide.
  --ip
    optional    string    query    Specifies the filtering result for IPv4 addresses, which are fuzzy matched. These IP addresses are private IP addresses of the ECS.
  --ip_eq
    optional    string    query    Specifies the filtering result for IPv4 addresses, which are exactly matched.
  --limit
    optional    integer    query    Specifies the maximum number of ECSs on one page. Each page contains 25 ECSs by default, and a maximum of 1000 ECSs are returned. For large volumes of data, you are advised to set the value to 100.
  --marker
    optional    string    query    The ID of the last server on a page is used as the pagination mark.
  --name
    optional    string    query    Specifies the ECS name, which is fuzzy matched.
  --not-tags
    optional    string    query    Obtains the ECSs with specified tags.
  --offset
    optional    integer    query    Specifies a page number.
    The value must be greater than or equal to 0 and the default value is 1.
    If the value is 0, the first page is displayed, which is the same as the value 1.
    You are advised to set the value to to 1.
  --reservation_id
    optional    string    query    Specifies the ID returned when ECSs are created in a batch by using OpenStack Nova API. This parameter is used to query ECSs created in a batch.
  --server_id
    optional    string    query    Specifies the ECS ID in the UUID format, which is exactly matched.
    
    Example: server_id=id1,id2
    
    NOTE:
    When using server_id as a filter criterion, you cannot specify other filter criteria at the same time. If server_id and other query parameters are specified, the server_id takes precedence over the other parameters to filter ECSs.
    If the ECS identified by server_id does not exist, the values of all parameters except id and fault are null in the server response.
    To avoid too long API URIs, you are advised to specify no more than 100 server_id at a time.
  --status
    optional    string    query    Specifies the ECS status.
    Options:
    ACTIVE, BUILD, ERROR, HARD_REBOOT, MIGRATING, REBOOT, REBUILD, RESIZE, REVERT_RESIZE, SHUTOFF, and VERIFY_RESIZE
    
    For details, see [ECS Statuses](https://support.huaweicloud.com/intl/en-us/api-ecs/ecs_08_0002.html)
  --tags
    optional    string    query    Obtains the ECSs with specified tags.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ECS ListServersDetails --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ECS ListServersDetails --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "flavor": "value",
    "ip": "value",
    "ip_eq": "value",
    "limit": 1,
    "marker": "value",
    "name": "value",
    "not-tags": "value",
    "offset": 1,
    "reservation_id": "value",
    "server_id": "value",
    "status": "value",
    "tags": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ECS ListServersDetails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Specifies the total number of ECSs.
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
  "count": 5,
  "servers": [
    {
      "OS-DCF:diskConfig": "MANUAL",
      "OS-EXT-AZ:availability_zone": "az1.dc1",
      "OS-EXT-SRV-ATTR:host": "az1.dc1",
      "OS-EXT-SRV-ATTR:hostname": "ecs-test",
      "OS-EXT-SRV-ATTR:hypervisor_hostname": "nova001@248",
      "OS-EXT-SRV-ATTR:instance_name": "instance-000ffcfa",
      "OS-EXT-SRV-ATTR:kernel_id": "",
      "OS-EXT-SRV-ATTR:launch_index": 0,
      "OS-EXT-SRV-ATTR:ramdisk_id": "",
      "OS-EXT-SRV-ATTR:reservation_id": "r-luu05mkl",
      "OS-EXT-SRV-ATTR:root_device_name": "/dev/sda",
      "OS-EXT-STS:power_state": 1,
      "OS-EXT-STS:vm_state": "active",
      "OS-SRV-USG:launched_at": "2018-06-19T07:47:17.173337",
      "accessIPv4": "",
      "accessIPv6": "",
      "addresses": {
        "0dae26c9-9a70-4392-93f3-87d53115d171": [
          {
            "addr": "192.168.0.116",
            "version": "4"
          }
        ]
      },
      "config_drive": "",
      "created": "2018-06-19T07:44:24Z",
      "description": "ecs-test01",
      "enterprise_project_id": "0",
      "flavor": {
        "asic_accelerators": [],
        "disk": "0",
        "gpus": [],
        "id": "c1.xlarge",
        "name": "c1.xlarge",
        "ram": "4096",
        "vcpus": "4"
      },
      "hostId": "309fc3c650ff6a1c9b20b975315f531814c3a512d8f3f5ffabb076fc",
      "host_status": "UP",
      "id": "9f819649-1f7c-44ea-a315-7aa6706de50b",
      "key_name": "KeyPair-3e89",
      "locked": false,
      "metadata": {
        "charging_mode": "0",
        "image_name": "HEC_Public_Cloudinit_CentOS_7.4_64bit",
        "metering.image_id": "af60e0d5-6952-4f3d-b0ed-31bb19d4a692",
        "metering.imagetype": "gold",
        "metering.resourcespeccode": "c1.xlarge.linux",
        "os_bit": "64",
        "os_type": "Linux",
        "vpc_id": "0dae26c9-9a70-4392-93f3-87d53115d171"
      },
      "name": "ecs-test01",
      "os:scheduler_hints": {},
      "progress": 0,
      "status": "ACTIVE",
      "tags": [],
      "tenant_id": "13c67a214ced4afb88d911ae4bd56666",
      "updated": "2018-06-19T07:49:49Z",
      "user_id": "71dff1b123b54093a00af1cb98c76666"
    },
    {
      "OS-DCF:diskConfig": "MANUAL",
      "OS-EXT-AZ:availability_zone": "az1.dc1",
      "OS-EXT-SRV-ATTR:host": "az1.dc1",
      "OS-EXT-SRV-ATTR:hostname": "ecs-5471",
      "OS-EXT-SRV-ATTR:hypervisor_hostname": "nova001@248",
      "OS-EXT-SRV-ATTR:instance_name": "instance-000ff19f",
      "OS-EXT-SRV-ATTR:kernel_id": "",
      "OS-EXT-SRV-ATTR:launch_index": 0,
      "OS-EXT-SRV-ATTR:ramdisk_id": "",
      "OS-EXT-SRV-ATTR:reservation_id": "r-3my5zkz1",
      "OS-EXT-SRV-ATTR:root_device_name": "/dev/vda",
      "OS-EXT-STS:power_state": 1,
      "OS-EXT-STS:vm_state": "active",
      "OS-SRV-USG:launched_at": "2018-06-15T08:56:59.017321",
      "accessIPv4": "",
      "accessIPv6": "",
      "addresses": {
        "0dae26c9-9a70-4392-93f3-87d53115d171": [
          {
            "addr": "192.168.0.243",
            "version": "4"
          }
        ]
      },
      "auto_terminate_time": "2021-01-12T23:34:02Z",
      "config_drive": "",
      "created": "2018-06-15T08:56:24Z",
      "description": "ecs-5471",
      "enterprise_project_id": "0",
      "flavor": {
        "asic_accelerators": [],
        "disk": "0",
        "gpus": [],
        "id": "s2.small.1",
        "name": "s2.small.1",
        "ram": "1024",
        "vcpus": "1"
      },
      "hostId": "309fc3c650ff6a1c9b20b975315f531814c3a512d8f3f5ffabb076fc",
      "host_status": "UP",
      "id": "c93a6639-5ca5-484f-9d1e-3c9a645c8286",
      "key_name": "KeyPair-3e89",
      "locked": false,
      "metadata": {
        "charging_mode": "1",
        "image_name": "HEC_Public_Cloudinit_CentOS_7.4_64bit",
        "metering.image_id": "af60e0d5-6952-4f3d-b0ed-31bb19d4a692",
        "metering.imagetype": "gold",
        "metering.order_id": "CS1806151652ACIDD",
        "metering.product_id": "00301-184015-0--0",
        "metering.resourcespeccode": "s2.small.1.linux",
        "os_bit": "64",
        "os_type": "Linux",
        "vpc_id": "0dae26c9-9a70-4392-93f3-87d53115d171"
      },
      "name": "ecs-5471",
      "os:scheduler_hints": {},
      "progress": 0,
      "status": "ACTIVE",
      "tags": [],
      "tenant_id": "13c67a214ced4afb88d911ae4bd56666",
      "updated": "2018-06-15T08:59:37Z",
      "user_id": "7ab967cfe70d4bada0b5d4aaadc46666"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

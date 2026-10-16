# ListBareMetalServerDetails

This API is used to query BMS details. The information that can be queried includes the BMS billing mode and whether the BMS is frozen.

- Service: BMS (BMS)
- API Version: v1
- Request: `GET /v1/{{project_id}}/baremetalservers/{{server_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --server_id
    required    string    path    Specifies the BMS ID.
```

## Examples

```bash
hcloud BMS ListBareMetalServerDetails --cli-profile=profileName --project_id=value --server_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  server.id
    string    Specifies the BMS ID in UUID format.
  server.user_id
    string    Specifies the ID of the user to which the BMS belongs. The value is in UUID format.
  server.name
    string    Specifies the BMS name.
  server.created
    string    Specifies the time when the BMS was created. The timestamp format is YYYY-MM-DDTHH:MM:SSZ (ISO 8601), for example, 2019-05-22T03:30:52Z.
  server.updated
    string    Specifies the time when the BMS was updated. The timestamp format is YYYY-MM-DDTHH:MM:SSZ (ISO 8601), for example, 2019-05-22T04:30:52Z.
  server.tenant_id
    string    Specifies the ID of the tenant owning the BMS. The value is in UUID format. This parameter specifies the same meaning as project_id.
  server.hostId
    string    Specifies the host ID of the BMS.
  server.addresses.{*}.[N].version
    string    Specifies the IP address version.4: indicates IPv4. 6: indicates IPv6.
  server.addresses.{*}.[N].addr
    string    Specifies the IP address.
  server.addresses.{*}.[N].OS-EXT-IPS:type
    string    Specifies the IP address type.fixed: indicates the private IP address.floating: indicates the EIP.
  server.addresses.{*}.[N].OS-EXT-IPS-MAC:mac_addr
    string    Specifies the MAC address.
  server.addresses.{*}.[N].OS-EXT-IPS:port_id
    string    Specifies the port ID corresponding to the IP address.
  server.key_name
    string    Specifies the key pair that is used to authenticate the BMS.
  server.image.id
    string    Specifies the image ID in UUID format.
  server.flavor.id
    string    Specifies the flavor ID of the BMS.
  server.flavor.name
    string    Specifies the flavor name of the BMS.
  server.flavor.disk
    string    Specifies the system disk size in the BMS flavor. The value 0 indicates that the disk size is not limited.
  server.flavor.vcpus
    string    Specifies the number of CPU cores in the BMS flavor.
  server.flavor.ram
    string    Specifies the memory size (MB) in the BMS flavor.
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
  server.security_groups.[N].name
    string    Specifies the security group name.
  server.security_groups.[N].id
    string    Specifies the security group ID
  server.accessIPv4
    string    This is a reserved attribute.
  server.accessIPv6
    string    This is a reserved attribute.
  server.status
    string    Specifies the BMS status. Value range:ACTIVE: Running, Stopping, Deleting BUILD: Creating ERROR: Faulty HARD_REBOOT: Forcibly Restarting REBOOT: Restarting DELETED: Deleted SHUTOFF: Stopped, Starting, Deleting, Rebuilding, Reinstalling OS, OS Reinstallation Failed, Frozen
  server.progress
    integer    This is a reserved attribute.
  server.config_drive
    string    Specifies whether to configure the config drive partition for the BMS. The value can be True or an empty string.
  server.metadata.EcmResStatus
    string    The frozen state of BMS
  server.metadata.chargingMode
    string    Specifies the billing type of the BMS. 1: yearly/monthly billing mode (pre-paid)
  server.metadata.metering.order_id
    string    Specifies the order ID for a yearly/monthly BMS.
  server.metadata.metering.product_id
    string    Specifies the product ID for a yearly/monthly BMS.
  server.metadata.vpc_id
    string    Specifies the ID of the VPC where the BMS is located.
  server.metadata.metering.image_id
    string    Specifies the image ID of the BMS.
  server.metadata.metering.imagetype
    string    Specifies the image type. The following types are supported:Public image: The value is gold.Private image: The value is private.Shared image: The value is shared.
  server.metadata.baremetalPortIDList
    string    Specifies NICs of the BMS.
  server.metadata.metering.resourcespeccode
    string    Specifies the flavor code of the BMS in {Flavor ID}.{os_type} format, for example,physical.o2.medium.linux.
  server.metadata.metering.resourcetype
    string    Specifies the resource type of the BMS. The value is __type_baremetal.
  server.metadata.image_name
    string    Specifies the image name of the BMS.
  server.metadata.op_svc_userid
    string    Specifies the user ID. You can obtain the user ID from My Credential on the management console.
  server.metadata.os_type
    string    Specifies the OS type. The value can be Linux or Windows.
  server.metadata.__bms_support_evs
    string    Specifies whether the BMS supports EVS disks.
  server.metadata.os_bit
    string    Specifies the number of bits in the OS: 32 or 64.
  server.OS-EXT-STS:task_state
    string    Specifies the task status of the BMS. This is an extended attribute. Examples:rebooting: The BMS is being restarted. reboot_started: The BMS is normally restarted. reboot_started_hard: The BMS is forcibly restarted. powering-off: The BMS is being powered off. powering-on: The BMS is being powered on. rebuilding: The BMS is being rebuilt. scheduling: The BMS is being scheduled. deleting: The BMS is being deleted.
  server.OS-EXT-STS:vm_state
    string    Specifies the stable BMS status. This is an extended attribute. Examples:active: The BMS is running.shutoff: The BMS is stopped.reboot: The BMS is restarted.
  server.OS-EXT-SRV-ATTR:host
    string    Specifies the host name of the BMS. This is an extended attribute.
  server.OS-EXT-SRV-ATTR:instance_name
    string    Specifies the BMS alias. This is an extended attribute.
  server.OS-EXT-STS:power_state
    integer    Specifies the power status of the BMS. This is an extended attribute. Examples:0: indicates NO STATE.1: indicates RUNNING.4: indicates SHUTDOWN.
  server.OS-EXT-SRV-ATTR:hypervisor_hostname
    string    Specifies the name of the host on which the BMS is deployed.
  server.OS-EXT-AZ:availability_zone
    string    Specifies the AZ where the BMS is located.
  server.OS-DCF:diskConfig
    string    Specifies the disk configuration. This is an extended attribute. The value can be:MANUAL: The API uses the partitioning scheme in the image and the file system to create a BMS. If the target flavor has a large disk, the API does not partition the remaining disk space. AUTO: The API uses a single partition with the same size as the disk of the target flavor to create a BMS. The API automatically adjusts the file system to adapt to the entire partition.
  server.fault.message
    string    Specifies the fault information.
  server.fault.code
    integer    Specifies the fault code.
  server.fault.details
    string    Specifies the fault details.
  server.fault.created
    string    Specifies the time when the fault occurred. The time is in ISO 8601 format.
  server.OS-SRV-USG:launched_at
    string    Specifies the time when the BMS was started.The timestamp format is ISO 8601, for example, 2019-05-22T03:23:59.000000.
  server.OS-SRV-USG:terminated_at
    string    Specifies the time when the BMS was deleted.The timestamp format is ISO 8601, for example, 2019-05-22T04:23:59.000000.
  server.os-extended-volumes:volumes_attached.[N].id
    string    Specifies the disk ID in UUID format.
  server.os-extended-volumes:volumes_attached.[N].delete_on_termination
    string    Specifies whether to delete the disk when deleting the BMS.true: Yes false: No
  server.os-extended-volumes:volumes_attached.[N].bootIndex
    string    Specifies whether it is a boot disk. 0 specifies a boot disk, and -1 specifies a non-boot disk.
  server.os-extended-volumes:volumes_attached.[N].device
    string    Specifies the device name of the disk, for example, /dev/sdb.
  server.description
    string    Specifies BMS information.
  server.host_status
    string    Specifies the status of the host that accommodates the BMS.UP: The nova-compute status is normal.UNKNOWN: The nova-compute status is unknown.DOWN: the nova-compute status is abnormal.MAINTENANCE: The nova-compute is in the maintenance state.Empty string: The BMS does not have host information.
  server.OS-EXT-SRV-ATTR:hostname
    string    Specifies the hostname of the BMS.
  server.OS-EXT-SRV-ATTR:reservation_id
    string    Specifies the reserved BMS IDs in the batch creation scenario.When BMSs are created in a batch, they have the same reservation_id.
  server.OS-EXT-SRV-ATTR:launch_index
    integer    Specifies the BMS startup sequence in the batch creation scenario.
  server.OS-EXT-SRV-ATTR:kernel_id
    string    Specifies the UUID of the kernel image when the AMI image is used. In other scenarios, leave this parameter blank.
  server.OS-EXT-SRV-ATTR:ramdisk_id
    string    Specifies the UUID of the Ramdisk image when the AMI image is used. In other scenarios, leave this parameter blank.
  server.OS-EXT-SRV-ATTR:root_device_name
    string    Specifies the device name of the BMS system disk, for example, /dev/sda.
  server.OS-EXT-SRV-ATTR:user_data
    string    Specifies the user_data specified during BMS creation. The value is encoded using Base64 or an empty string.
  server.locked
    boolean    Specifies whether the BMS is locked.true: The BMS is locked.false: The BMS is not locked.
  server.tags.[N]
    array<string>    Specifies tags of the BMS.
  server.os:scheduler_hints.dec_baremetal.[N]
    array<string>    Specifies whether to create the BMS in a DeC. The value can be share or dedicate. Constraints:If this parameter is not specified, the default value is share. To create a BMS in a DeC, set this parameter to dedicate.
  server.enterprise_project_id
    string    Specifies the ID of the enterprise project to which the BMS belongs.
  server.sys_tags.[N].key
    string    Specifies the tag key.It contains a maximum of 36 Unicode characters.It cannot be left blank.It cannot contain ASCII characters (0–31) or special characters. The tag key of a BMS must be unique.
  server.sys_tags.[N].value
    string    Specifies the tag value.A tag value contains a maximum of 43 Unicode characters and can be left blank.It cannot contain ASCII characters (0–31) or special characters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "server": {
    "OS-DCF:diskConfig": "MANUAL",
    "OS-EXT-AZ:availability_zone": "az-dc-1",
    "OS-EXT-SRV-ATTR:host": "bms.dc1",
    "OS-EXT-SRV-ATTR:hostname": "bms-6e18",
    "OS-EXT-SRV-ATTR:hypervisor_hostname": "nova002@2",
    "OS-EXT-SRV-ATTR:instance_name": "instance-00154f94",
    "OS-EXT-SRV-ATTR:kernel_id": "",
    "OS-EXT-SRV-ATTR:launch_index": 0,
    "OS-EXT-SRV-ATTR:ramdisk_id": "",
    "OS-EXT-SRV-ATTR:reservation_id": "r-08tuyo8v",
    "OS-EXT-SRV-ATTR:root_device_name": "/dev/sda",
    "OS-EXT-SRV-ATTR:user_data": "IyEvYmluL2Jhc2gKZWNobyAncm9vdDokNiRtTGM1REEkN3IvWFVZaEI0VG1YZ0FCT1F2SE4wOHNoWTVZcDYzUXFDTTVyMHpmWjhJLkJlNW92UlU2QW85a25QNlZUVnhkckF5RTJtdC40S0NxcXBBNUVuUVppNC4nIHwgY2hwYXNzd2QgLWU7",
    "OS-EXT-STS:power_state": 1,
    "OS-EXT-STS:vm_state": "active",
    "OS-SRV-USG:launched_at": "2018-09-18T02:46:07.954587",
    "accessIPv4": "",
    "accessIPv6": "",
    "addresses": {
      "5849fdf1-9d79-4589-80c2-fe557990c417": [
        {
          "OS-EXT-IPS-MAC:mac_addr": "fa:16:3e:25:56:c3",
          "OS-EXT-IPS:port_id": "9e62503b-094e-4c6e-bc95-f10bbfb455d5",
          "OS-EXT-IPS:type": "fixed",
          "addr": "192.168.1.216",
          "version": "4"
        },
        {
          "OS-EXT-IPS-MAC:mac_addr": "fa:16:3e:25:56:c3",
          "OS-EXT-IPS:port_id": "9e62503b-094e-4c6e-bc95-f10bbfb455d5",
          "OS-EXT-IPS:type": "floating",
          "addr": "10.154.72.77",
          "version": "4"
        }
      ]
    },
    "config_drive": "",
    "created": "2018-09-18T02:43:26Z",
    "description": "bms-6e18",
    "enterprise_project_id": "2c7b6d77-9013-4d74-a221-2f612fc56372",
    "flavor": {
      "asic_accelerators": [],
      "disk": "9309",
      "gpus": [],
      "id": "physical.o2.medium",
      "name": "physical.o2.medium",
      "ram": "193047",
      "vcpus": "32"
    },
    "hostId": "cd243addb5d2c64e89218180b7a3ed95abe6882e81c337cc563137df",
    "host_status": "UP",
    "id": "53206ed0-56de-4d6b-b7ee-ffc62ca26f43",
    "image": [
      {
        "id": "8589958c-6bc7-40c6-b81b-3fe4cd2e3d85"
      }
    ],
    "locked": false,
    "metadata": {
      "agency_name": "CES_test",
      "baremetalPortIDList": "[9e62503b-094e-4c6e-bc95-f10bbfb455d5]",
      "chargingMode": "1",
      "image_name": "redhat_7_2",
      "metering.image_id": "8589958c-6bc7-40c6-b81b-3fe4cd2e3d85",
      "metering.order_id": "CS1809181040HCFC2",
      "metering.product_id": "00301-74069-0--0",
      "metering.resourcespeccode": "physical.o2.medium.linux",
      "metering.resourcetype": "hws.resource.type.pm",
      "op_svc_userid": "745973c535ec4d4caba86f6f9419ff6d",
      "os_bit": "64",
      "os_type": "Linux",
      "regionId": "cn-north-1",
      "vpc_id": "5849fdf1-9d79-4589-80c2-fe557990c417"
    },
    "name": "bms-test1",
    "os:scheduler_hints": {},
    "progress": 0,
    "status": "ACTIVE",
    "sys_tags": [
      {
        "key": "_sys_enterprise_project_id",
        "value": "2c7b6d77-9013-4d74-a221-2f612fc56372"
      }
    ],
    "tags": [
      "__type_baremetal"
    ],
    "tenant_id": "bbf1946d374b44a0a2a95533562ba954",
    "updated": "2018-09-18T09:29:44Z",
    "user_id": "3fc5ab2b0c544979abcaafd86edd80e6"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
